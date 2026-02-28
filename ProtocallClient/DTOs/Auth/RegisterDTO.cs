using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.DTOs.Auth
{
    public class RegisterDTO
    {
        public string Email { get; set; } = string.Empty;
        public string Username { get; set; } = string.Empty;
        public string FirstName { get; set; } = string.Empty;
        public string LastName { get; set; } = string.Empty;

    }
}
