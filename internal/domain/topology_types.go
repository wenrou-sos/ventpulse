package domain

import (
	"strings"
	"time"
)

type NodeKind string

const (
	NodeIntake   NodeKind = "进风井"
	NodeJunction NodeKind = "联络点"
	NodeWorkface NodeKind = "工作面"
	NodeReturn   NodeKind = "回风井"
)

type Node struct {
	Key  string   `json:"key"`
	Name string   `json:"name"`
	Kind NodeKind `json:"kind"`
}

func (n Node) Validate() error {
	if len(strings.TrimSpace(n.Key)) < 2 || len(n.Key) > 40 {
		return Invalid("节点标识", "长度需在 2 到 40 个字符之间")
	}
	if len([]rune(strings.TrimSpace(n.Name))) < 2 {
		return Invalid("节点名称", "至少 2 个字符")
	}
	switch n.Kind {
	case NodeIntake, NodeJunction, NodeWorkface, NodeReturn:
		return nil
	default:
		return Invalid("节点类型", "不受支持")
	}
}

type Route struct {
	Key        string  `json:"key"`
	From       string  `json:"from"`
	To         string  `json:"to"`
	Enabled    bool    `json:"enabled"`
	DesignFlow float64 `json:"design_flow"`
}

func (r Route) Validate() error {
	if r.Key == "" || r.From == "" || r.To == "" {
		return Invalid("风路", "标识和端点不能为空")
	}
	if r.From == r.To {
		return Invalid("风路", "不能形成自环")
	}
	if r.DesignFlow <= 0 || r.DesignFlow > 500 {
		return Invalid("设计风量", "需在 0 到 500 立方米每秒之间")
	}
	return nil
}

type TopologyStatus string

const (
	TopologyDraft      TopologyStatus = "草稿"
	TopologyPublished  TopologyStatus = "已发布"
	TopologySuperseded TopologyStatus = "已替代"
)

type Topology struct {
	ID          ID                `json:"id"`
	Name        string            `json:"name"`
	Version     int               `json:"version"`
	Status      TopologyStatus    `json:"status"`
	Owner       string            `json:"owner"`
	Nodes       map[string]Node   `json:"nodes"`
	Routes      map[string]Route  `json:"routes"`
	Devices     map[string]Device `json:"devices"`
	Sensors     map[string]Sensor `json:"sensors"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	PublishedAt *time.Time        `json:"published_at,omitempty"`
}
