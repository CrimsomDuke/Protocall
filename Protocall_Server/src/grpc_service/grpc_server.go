package grpc_server

import (
	"fmt"
	"io"
	"sync"

	"crimsomlabs.com/protocall_server/proto" // Adjust this to your actual generated path
)

type CallGrpcServer struct {
	proto.UnimplementedCallServiceServer
	Sessions sync.Map
}

// SubscribeNotifications: When a Blazor app connects, we keep the stream open
func (s *CallGrpcServer) SubscribeNotifications(empty *proto.Empty, stream proto.CallService_SubscribeNotificationsServer) error {
	// 1. Get UserID from context (In a real app, extract from JWT metadata)
	var userID int64 = 123 // Placeholder logic

	// 2. Save the stream so we can "Push" to it later
	s.Sessions.Store(userID, stream)
	fmt.Printf("User %d is now online for notifications\n", userID)

	// 3. Keep the connection alive. If this function returns, the stream closes.
	<-stream.Context().Done()

	s.Sessions.Delete(userID)
	fmt.Printf("User %d disconnected\n", userID)
	return nil
}

func (s *CallGrpcServer) StreamAudio(stream proto.CallService_StreamAudioServer) error {
	// 1. Initial identification (Usually handled via JWT Metadata)
	// For now, we'll assume the first packet identifies the sender
	var userID int64

	for {
		// Receive the raw PCM packet from Blazor
		packet, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		if userID == 0 {
			userID = packet.SenderId
			// Link this audio stream to the user's session
			if val, ok := s.Sessions.Load(userID); ok {
				val.(*UserSession).AudioStream = stream
				val.(*UserSession).CurrentCallID = packet.CallId
			}
		}

		// 2. BROADCAST LOGIC (The "Switch")
		// Iterate through all online users and find participants of THIS call
		s.Sessions.Range(func(key, value interface{}) bool {
			session := value.(*UserSession)

			// Condition: User is in the same call AND is not the sender
			if session.CurrentCallID == packet.CallId && session.UserID != userID {
				if session.AudioStream != nil {
					// Send the raw bytes to the other participant
					err := session.AudioStream.Send(packet)
					if err != nil {
						fmt.Printf("Error routing audio to %d: %v\n", session.UserID, err)
					}
				}
			}
			return true
		})
	}
}

// NotifyUser: A helper method for your Gin Controller to trigger a push
func (s *CallGrpcServer) NotifyUser(userID int64, note *proto.Notification) {
	if val, ok := s.Sessions.Load(userID); ok {
		stream := val.(proto.CallService_SubscribeNotificationsServer)
		stream.Send(note)
	}
}
