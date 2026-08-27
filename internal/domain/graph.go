package domain

import "fmt"

func (t Topology) ValidatePublished() error {
	if len(t.Nodes) < 3 {
		return Invalid("拓扑节点", "至少需要三个节点")
	}
	intakes := []string{}
	workfaces := []string{}
	for key, node := range t.Nodes {
		if node.Kind == NodeIntake {
			intakes = append(intakes, key)
		}
		if node.Kind == NodeWorkface {
			workfaces = append(workfaces, key)
		}
	}
	if len(intakes) == 0 || len(workfaces) == 0 {
		return Invalid("拓扑", "至少需要进风井和工作面")
	}
	for _, target := range workfaces {
		reachable := false
		for _, start := range intakes {
			if t.hasPath(start, target, nil) {
				reachable = true
				break
			}
		}
		if !reachable {
			return Invalid("拓扑连通性", fmt.Sprintf("工作面 %s 没有进风路径", target))
		}
	}
	if err := ValidateInterlocks(t.Devices); err != nil {
		return err
	}
	return nil
}
func (t Topology) hasPath(start, target string, blocked map[string]bool) bool {
	queue := []string{start}
	visited := map[string]bool{}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current == target {
			return true
		}
		if visited[current] {
			continue
		}
		visited[current] = true
		for _, route := range t.Routes {
			if route.Enabled && route.From == current && !blocked[route.To] {
				queue = append(queue, route.To)
			}
		}
	}
	return false
}
func (t Topology) AffectedNodes(origin string) []string {
	blocked := map[string]bool{}
	for _, device := range t.Devices {
		if device.Kind == DeviceDoor && device.Observed == StateClosed {
			blocked[device.NodeKey] = true
		}
	}
	queue := []string{origin}
	visited := map[string]bool{}
	result := []string{}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if visited[current] || blocked[current] && current != origin {
			continue
		}
		visited[current] = true
		result = append(result, current)
		for _, route := range t.Routes {
			if route.Enabled && route.From == current {
				queue = append(queue, route.To)
			}
		}
	}
	return result
}
