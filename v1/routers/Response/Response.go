package Response

import "MythicStone/v1/model/wow/playerModel"

type PlayerResponse struct {
	Info     *playerModel.PlayerBaseInfo              `json:"info"`
	Best     *playerModel.BestScoreBase               `json:"best_score"`
	ThisWeek *playerModel.ThisWeekDungeonSummaryBase  `json:"current_period"`
	Current  *playerModel.RoleDungeonScoreSummaryBase `json:"current"`
	Hero     string                                   `json:"hero"`
}

const (
	Info = iota + 1
	Success
	Caution
	Error
)

type Message struct {
	Level int    `json:"level"`
	Msg   string `json:"content"`
}
type Response struct {
	Message *Message    `json:"message"`
	Data    interface{} `json:"data"`
}

func (r *Response) AddMessage(level int, msg string) {
	r.Message = &Message{
		Level: level,
		Msg:   msg,
	}
}

func (r *Response) AddError(msg string) {
	r.Message = &Message{
		Level: Error,
		Msg:   msg,
	}
}

func (r *Response) AddSuccess(data interface{}) {
	r.Message = &Message{
		Level: Success,
		Msg:   "success",
	}
	r.Data = data
}
