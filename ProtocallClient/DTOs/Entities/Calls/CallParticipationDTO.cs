using ProtocallClient.DTOs.Users;
using System;
using System.Collections.Generic;
using System.Text;
using System.Text.Json.Serialization;

namespace ProtocallClient.DTOs.Entities.Calls
{
    public class CallParticipationDTO
    {
        public int Id { get; set; }

        [JsonPropertyName("user_id")]
        public int UserId { get; set; }

        [JsonPropertyName("call_id")]
        public int CallId { get; set; }

        public UserDTO User { get; set; }
        public CallDTO Call { get; set; }

        public CallParticipationDTO() { }

        public CallParticipationDTO(int id, int userId, int callId, UserDTO user, CallDTO call)
        {
            Id = id;
            UserId = userId;
            CallId = callId;
            User = user;
            Call = call;
        }
    }
}
