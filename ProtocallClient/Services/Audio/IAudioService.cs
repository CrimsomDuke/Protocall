using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.Services.Audio
{
    public interface IAudioService
    {
        string AudioDeviceName { get; set; }
        bool IsRecording { get; }
        Task StartRecording();
        Task StopRecording();
        IAsyncEnumerable<byte[]> GetAudioStreamAsync(CancellationToken ct);

        Task PlayAudioChunkAsync(byte[] chunk);

        Task<bool> CheckAndRequestMicPermissions();

    }
}
