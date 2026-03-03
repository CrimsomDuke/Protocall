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
        private WaveOutEvent _waveOut;
        private BufferedWaveProvider _waveProvider;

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

        public async Task StopRecording()
        {
            IsRecording = false;
            _waveOut?.Stop();
            _waveOut?.Dispose();
            _waveOut = null;
            await Task.CompletedTask;
        }

        public async Task PlayAudioChunkAsync(byte[] chunk)
        {
            if (_waveOut == null)
            {
                _waveOut = new WaveOutEvent();
                // Match your recording format: 16000Hz, 16-bit, 1 Channel
                _waveProvider = new BufferedWaveProvider(new WaveFormat(16000, 16, 1))
                {
                    DiscardOnBufferOverflow = true
                };
                _waveOut.Init(_waveProvider);
                _waveOut.Play();
            }

            _waveProvider.AddSamples(chunk, 0, chunk.Length);
            await Task.CompletedTask;
        }

        public Task<bool> CheckAndRequestMicPermissions()
        {
            Console.WriteLine("Windows does not require explicit microphone permissions, but ensure your app has the necessary capabilities declared.");
            return Task.FromResult(true);
        }
    }
}
