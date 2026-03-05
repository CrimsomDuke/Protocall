package grpc_server

import "crimsomlabs.com/protocall_server/proto"

type UserSession struct {
	UserID        int64
	NotifyStream  proto.CallService_SubscribeNotificationsServer
	AudioStream   proto.CallService_StreamAudioServer
	CurrentCallID int64 // Track which call they are physically in
}
