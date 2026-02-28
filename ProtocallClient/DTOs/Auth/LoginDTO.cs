using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.DTOs.Auth
{
    public class LoginDTO
    {
        public string Username { get; set; } = string.Empty;
        public string Password { get; set; } = string.Empty;
        public LoginDTO()
        {
        }
    }
}
