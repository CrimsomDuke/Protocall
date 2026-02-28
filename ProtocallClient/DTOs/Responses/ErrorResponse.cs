using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.DTOs.Responses
{
    public class ErrorResponse
    {
        public string Error { get; set; } = string.Empty;

        public override string ToString()
        {
            return Error;
        }
    }
}
