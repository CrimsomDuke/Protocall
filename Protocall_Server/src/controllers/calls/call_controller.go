package calls

import (
	"fmt"
	"net/http"
	"time"

	"crimsomlabs.com/protocall_server/src/conn"
	"crimsomlabs.com/protocall_server/src/middlewares"
	"crimsomlabs.com/protocall_server/src/models/calls"
	"crimsomlabs.com/protocall_server/src/shared/wrappers"
	"crimsomlabs.com/protocall_server/src/viewmodels"
	"github.com/gin-gonic/gin"
)

type CallController struct {
}

func NewCallController() *CallController {
	return &CallController{}
}

func (cc *CallController) Init(g *gin.RouterGroup) {
	callGroup := g.Group("/calls")
	callGroup.POST("/start", cc.StartCall, middlewares.AuthMiddleware())
	callGroup.POST("/end", cc.EndCall, middlewares.AuthMiddleware())
}

// StartCall creates a new call and its participations
func (cc *CallController) StartCall(c *gin.Context) {
	var baseResult wrappers.BaseResult[calls.Call]

	var startCallVM viewmodels.StartCallViewModel
	if err := c.ShouldBindJSON(&startCallVM); err != nil {
		baseResult.ErrorMessage = err.Error()
		baseResult.Success = false
		c.JSON(http.StatusBadRequest, baseResult)
		return
	}

	// Create the Call object
	call := calls.Call{
		StartedAt: time.Now(),
	}
	if err := conn.DbInstance.Create(&call).Error; err != nil {
		baseResult.ErrorMessage = err.Error()
		baseResult.Success = false
		c.JSON(http.StatusInternalServerError, baseResult)
		return
	}

	var callParticipations []calls.CallParticipation
	// Create CallParticipation objects
	for _, userID := range startCallVM.CallMembersIDs {
		callParticipation := calls.CallParticipation{
			UserID: userID,
			CallID: call.ID,
		}
		if err := conn.DbInstance.Create(&callParticipation).Error; err != nil {
			fmt.Println(err.Error())
			baseResult.ErrorMessage = err.Error()
			baseResult.Success = false
			c.JSON(http.StatusInternalServerError, baseResult)
			return
		}
		callParticipations = append(callParticipations, callParticipation)
	}

	call.CallParticipations = callParticipations

	baseResult.Success = true
	baseResult.Result = call

	c.JSON(http.StatusCreated, baseResult)
}

// EndCall updates the call by setting the end date
func (cc *CallController) EndCall(c *gin.Context) {
	var baseResult wrappers.BaseResult[calls.Call]

	var endCallVM viewmodels.EndCallViewModel
	if err := c.ShouldBindJSON(&endCallVM); err != nil {
		baseResult.ErrorMessage = err.Error()
		baseResult.Success = false
		c.JSON(http.StatusBadRequest, baseResult)
		return
	}

	// Update the Call object
	var call calls.Call
	if err := conn.DbInstance.Model(&call).
		Where("id = ?", endCallVM.CallId).
		Update("ended_at", time.Now()).Error; err != nil {
		baseResult.ErrorMessage = err.Error()
		baseResult.Success = false
		c.JSON(http.StatusInternalServerError, baseResult)
		return
	}

	baseResult.Success = true
	baseResult.Result = call
	c.JSON(http.StatusOK, baseResult)
}
