package calls

import (
	"crimsomlabs.com/protocall_server/src/conn"
	"crimsomlabs.com/protocall_server/src/middlewares"
	"crimsomlabs.com/protocall_server/src/models/calls"
	"crimsomlabs.com/protocall_server/src/viewmodels"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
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
	var startCallVM viewmodels.StartCallViewModel
	if err := c.ShouldBindJSON(&startCallVM); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Create the Call object
	call := calls.Call{
		StartedAt: time.Now(),
	}
	if err := conn.DbInstance.Create(&call).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create call"})
		return
	}

	// Create CallParticipation objects
	for _, userID := range startCallVM.CallMembersIDs {
		callParticipation := calls.CallParticipation{
			UserID: userID,
			CallID: call.ID,
		}
		if err := conn.DbInstance.Create(&callParticipation).Error; err != nil {
			fmt.Println(err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create call participation"})
			return
		}
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Call started successfully", "call_id": call.ID})
}

// EndCall updates the call by setting the end date
func (cc *CallController) EndCall(c *gin.Context) {
	var endCallVM viewmodels.EndCallViewModel
	if err := c.ShouldBindJSON(&endCallVM); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Update the Call object
	if err := conn.DbInstance.Model(&calls.Call{}).
		Where("id = ?", endCallVM.CallId).
		Update("ended_at", time.Now()).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to end call"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Call ended successfully"})
}
