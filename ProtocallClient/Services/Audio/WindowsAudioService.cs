using NAudio.Wave;
using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Text;
using System.Threading.Channels;

namespace ProtocallClient.Services.Audio
{
    public class WindowsAudioService : IAudioService
    {

        private WaveInEvent _waveSource;
        private Channel<byte[]> _audioChannel;

        public string AudioDeviceName { get; set; } = "unknown";
        public bool IsRecording { get; set; }

        public Task StartRecording()
        {
            _audioChannel = Channel.CreateUnbounded<byte[]>();
            _waveSource = new WaveInEvent { WaveFormat = new WaveFormat(16000, 1) };

            _waveSource.DataAvailable += (s, e) => {
                _audioChannel.Writer.TryWrite(e.Buffer.ToArray());
            };

            _waveSource.StartRecording();
            return Task.CompletedTask;
        }

        public async IAsyncEnumerable<byte[]> GetAudioStreamAsync([EnumeratorCancellation] CancellationToken ct)
        {
            while (await _audioChannel.Reader.WaitToReadAsync(ct))
            {
                while (_audioChannel.Reader.TryRead(out var data))
                {
                    yield return data;
                }
            }
        }

        public Task StopRecording()
        {
            _waveSource?.StopRecording();
            _audioChannel?.Writer.Complete();
            return Task.CompletedTask;
        }
    }
}
