package viewmodels

type StartCallViewModel struct {
	CallMembersIDs []int64 `json:"call_members_ids" binding:"required"`
}

type EndCallViewModel struct {
	CallId int64 `json:"call_id" binding:"required"`
}
