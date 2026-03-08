using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.Services.Utils
{
    public class AppState
    {
        public string Token { get; set; } = string.Empty;
        public string Username { get; set; } = string.Empty;
        public int UserId { get; set; } = 0;

        public event Action OnChange = delegate { };
        public void NotifyStateChanged() => OnChange?.Invoke();
    }
}
