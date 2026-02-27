using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.Services.Audio
{
    public interface IAudioService
    {
        string AudioDeviceName { get; set; }
        void Start();
        void Stop();
    }
}
