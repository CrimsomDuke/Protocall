using System;
using System.Collections.Generic;
using System.Text;
using System.Text.Json.Serialization;

namespace ProtocallClient.DTOs.Responses.Entities
{
    public class EndCallRequest
    {
        [JsonPropertyName("call_id")]
        public int CallID { get; set; }
        public EndCallRequest(int callID)
        {
            CallID = callID;
        }
    }
}
