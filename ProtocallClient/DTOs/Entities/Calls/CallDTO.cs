using System;
using System.Collections.Generic;
using System.Text;
using System.Text.Json.Serialization;

namespace ProtocallClient.DTOs.Entities.Calls
{
    public class CallDTO
    {
        public int Id { get; set; }
        [JsonPropertyName("started_at")]
        public DateTime StartedAt {  get; set; }
        [JsonPropertyName("ended_at")]
        public DateTime LastUpdatedAt { get; set; }
        [JsonPropertyName("call_participations")]
        public List<CallParticipationDTO> Participants { get; set; }

        public CallDTO()
        {
            Participants = new List<CallParticipationDTO>();
            StartedAt = DateTime.UtcNow;
            LastUpdatedAt = DateTime.UtcNow;
        }
        public CallDTO(int id, DateTime startedAt, DateTime lastUpdatedAt, List<CallParticipationDTO> participants)
        {
            Id = id;
            StartedAt = startedAt;
            LastUpdatedAt = lastUpdatedAt;
            Participants = participants ?? new List<CallParticipationDTO>();
        }

    }
}
