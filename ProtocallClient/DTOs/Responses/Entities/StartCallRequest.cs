using System;
using System.Collections.Generic;
using System.Text;
using System.Text.Json.Serialization;

namespace ProtocallClient.DTOs.Responses.Entities
{
    public class StartCallRequest
    {
        [JsonPropertyName("call_members_ids")]
        public List<int> CallMembersIDs { get; set; }
        public StartCallRequest(List<int> callMembersIDs)
        {
            CallMembersIDs = callMembersIDs;
        }

    }
}
