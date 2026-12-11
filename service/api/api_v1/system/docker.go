package system

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"time"

	"github.com/gin-gonic/gin"
)

type DockerApi struct{}

type dockerContainerRaw struct {
	Id     string   `json:"Id"`
	Names  []string `json:"Names"`
	Image  string   `json:"Image"`
	State  string   `json:"State"`
	Status string   `json:"Status"`
}

type DockerContainerItem struct {
	Id     string `json:"id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	State  string `json:"state"`
	Status string `json:"status"`
	IsSelf bool   `json:"isSelf"`
}

type DockerActionReq struct {
	Id     string `json:"id" binding:"required"`
	Action string `json:"action" binding:"required"`
}

// 创建通过宿主机 /var/run/docker.sock 通信的 HTTP 客户端
func newDockerHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 25 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				d := net.Dialer{Timeout: 5 * time.Second}
				return d.DialContext(ctx, "unix", "/var/run/docker.sock")
			},
		},
	}
}

// 判断是否为当前 sun-panel 容器自身，防止误停
func isSelfContainer(id, name string) bool {
	hostname, _ := os.Hostname()
	if hostname != "" && strings.HasPrefix(id, hostname) {
		return true
	}
	lower := strings.ToLower(name)
	return lower == "sun-panel" || strings.HasPrefix(lower, "sun-panel-")
}

// GetContainers 获取宿主机所有 Docker 容器列表及运行状态
func (a *DockerApi) GetContainers(c *gin.Context) {
	client := newDockerHTTPClient()
	resp, err := client.Get("http://docker/containers/json?all=true")
	if err != nil {
		apiReturn.Error(c, "无法连接 Docker Socket，请检查是否挂载 /var/run/docker.sock: "+err.Error())
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		apiReturn.Error(c, fmt.Sprintf("Docker API 返回异常 (%d): %s", resp.StatusCode, strings.TrimSpace(string(body))))
		return
	}

	var rawList []dockerContainerRaw
	if err := json.NewDecoder(resp.Body).Decode(&rawList); err != nil {
		apiReturn.Error(c, "解析容器列表失败: "+err.Error())
		return
	}

	items := make([]DockerContainerItem, 0, len(rawList))
	for _, r := range rawList {
		name := r.Id[:12]
		if len(r.Names) > 0 {
			name = strings.TrimPrefix(r.Names[0], "/")
		}
		items = append(items, DockerContainerItem{
			Id:     r.Id,
			Name:   name,
			Image:  r.Image,
			State:  r.State,
			Status: r.Status,
			IsSelf: isSelfContainer(r.Id, name),
		})
	}

	// 按名称字母序排序，方便查找
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	apiReturn.SuccessData(c, items)
}

// ControlContainer 启动、停止或重启指定 Docker 容器
func (a *DockerApi) ControlContainer(c *gin.Context) {
	var req DockerActionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action != "start" && action != "stop" && action != "restart" {
		apiReturn.Error(c, "不支持的操作类型，仅支持 start / stop / restart")
		return
	}

	// 禁止停止 sun-panel 自身，避免面板失联
	client := newDockerHTTPClient()
	if action == "stop" {
		if inspectResp, err := client.Get("http://docker/containers/" + req.Id + "/json"); err == nil {
			defer inspectResp.Body.Close()
			var info struct {
				Id   string `json:"Id"`
				Name string `json:"Name"`
			}
			if json.NewDecoder(inspectResp.Body).Decode(&info) == nil {
				if isSelfContainer(info.Id, strings.TrimPrefix(info.Name, "/")) {
					apiReturn.Error(c, "为防止面板失联，禁止停止 sun-panel 自身容器")
					return
				}
			}
		}
	}

	url := fmt.Sprintf("http://docker/containers/%s/%s", req.Id, action)
	httpReq, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		apiReturn.Error(c, "操作 Docker 失败: "+err.Error())
		return
	}
	defer resp.Body.Close()

	// Docker API 成功时返回 204 No Content 或 304 Not Modified（已处于目标状态）
	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusNotModified || resp.StatusCode == http.StatusOK {
		apiReturn.Success(c)
		return
	}

	body, _ := io.ReadAll(resp.Body)
	apiReturn.Error(c, fmt.Sprintf("操作失败 (%d): %s", resp.StatusCode, strings.TrimSpace(string(body))))
}
