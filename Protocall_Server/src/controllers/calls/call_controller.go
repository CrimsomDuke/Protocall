package calls

import (
	"fmt"
	"net/http"
	"time"

	"crimsomlabs.com/protocall_server/proto"
	"crimsomlabs.com/protocall_server/src/conn"
	grpc_server "crimsomlabs.com/protocall_server/src/grpc_service"
	"crimsomlabs.com/protocall_server/src/middlewares"
	"crimsomlabs.com/protocall_server/src/models/calls"
	"crimsomlabs.com/protocall_server/src/services"
	"crimsomlabs.com/protocall_server/src/shared/wrappers"
	"crimsomlabs.com/protocall_server/src/viewmodels"
	"github.com/gin-gonic/gin"
)

type CallController struct {
	CallServer *grpc_server.CallGrpcServer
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

	token := c.Request.Header.Get("Authorization")
	token = token[len("Bearer "):]

	user, _ := services.UserServiceInstance.GetUserByToken(token)
	if user == nil {
		baseResult.Success = false
		baseResult.ErrorMessage = "User not found or unauthorized"
		c.JSON(http.StatusUnauthorized, baseResult)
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

	call.CreatorName = user.Username

	go func() {
		for _, userID := range startCallVM.CallMembersIDs {
			if userID == user.ID {
				continue
			}
			cc.CallServer.NotifyUser(userID, &proto.Notification{
				Type: "INCOMING_CALL",
				// Now call.CreatorName is guaranteed to be set
				Message:  fmt.Sprintf("Incoming call from %s", call.CreatorName),
				CallCode: call.Code,
			})
		}
	}()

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

	var participants []calls.CallParticipation
	if err := conn.DbInstance.Model(&participants).
		Where("call_id = ?", endCallVM.CallId).
		Find(&participants).Error; err != nil {
		baseResult.ErrorMessage = err.Error()
		baseResult.Success = false
		c.JSON(http.StatusInternalServerError, baseResult)
		return
	}

	go func() {
		for _, p := range participants {
			// Skip the person who hung up (using the 'user' object from your StartCall logic or Auth)

			cc.CallServer.NotifyUser(p.UserID, &proto.Notification{
				Type:     "CALL_ENDED",
				Message:  "The call has ended",
				CallCode: "",
			})
		}

	}()

	baseResult.Success = true
	baseResult.Result = call
	c.JSON(http.StatusOK, baseResult)
}
