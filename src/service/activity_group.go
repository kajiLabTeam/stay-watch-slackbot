package service

import "github.com/kajiLabTeam/stay-watch-slackbot/model"

// ActivityGroupEvent はグループに所属する活動
type ActivityGroupEvent struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	MinNumber int    `json:"minNumber"`
}

// ActivityGroupResponse はグループ 1 件
type ActivityGroupResponse struct {
	ID        uint                 `json:"id"`
	Name      string               `json:"name"`
	SortOrder int                  `json:"sortOrder"`
	MinNumber int                  `json:"minNumber"`
	Events    []ActivityGroupEvent `json:"events"`
}

// GetActivityGroups は全グループを所属する活動つきで返す
func GetActivityGroups() ([]ActivityGroupResponse, error) {
	var g model.ActivityGroup
	groups, err := g.ReadAll()
	if err != nil {
		return nil, err
	}
	out := make([]ActivityGroupResponse, 0, len(groups))
	for _, grp := range groups {
		out = append(out, newActivityGroupResponse(grp))
	}
	return out, nil
}

func newActivityGroupResponse(g model.ActivityGroup) ActivityGroupResponse {
	events := make([]ActivityGroupEvent, 0, len(g.Events))
	for _, e := range g.Events {
		events = append(events, ActivityGroupEvent{ID: e.ID, Name: e.Name, MinNumber: e.MinNumber})
	}
	return ActivityGroupResponse{
		ID:        g.ID,
		Name:      g.Name,
		SortOrder: g.SortOrder,
		MinNumber: groupMinNumber(g.Events),
		Events:    events,
	}
}

// groupMinNumber はグループの最低人数＝所属活動の最低人数のうち最小のもの。活動がなければ 0
func groupMinNumber(events []model.Event) int {
	m := 0
	for i, e := range events {
		if i == 0 || e.MinNumber < m {
			m = e.MinNumber
		}
	}
	return m
}
