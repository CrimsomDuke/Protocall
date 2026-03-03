
#if ANDROID
using Android.Media;
using System.Runtime.CompilerServices;

namespace ProtocallClient.Services.Audio
{
    public class AndroidAudioService : IAudioService
    {
        private AudioRecord _audioRecord;

        private AudioTrack _audioTrack;

        private int _bufferSize;
        private readonly int _sampleRate = 16000;

        public string AudioDeviceName { get; set; } = "Android Microphone";
        public bool IsRecording { get; set; }

        public async Task StartRecording()
        {
            if (IsRecording) return;

            // Calculate min buffer size for 16kHz Mono 16-bit PCM
            _bufferSize = AudioRecord.GetMinBufferSize(
                _sampleRate,
                ChannelIn.Mono,
                Encoding.Pcm16bit);

            if (_bufferSize < 0)
                throw new Exception("Microphone hardware initialization failed.");

            _audioRecord = new AudioRecord(
                AudioSource.Mic,
                _sampleRate,
                ChannelIn.Mono,
                Encoding.Pcm16bit,
                _bufferSize);

            if (_audioRecord.State != State.Initialized)
                throw new Exception("AudioRecord state not initialized. Check permissions.");

            _audioRecord.StartRecording();
            IsRecording = true;

            await Task.CompletedTask;
        }

        public async IAsyncEnumerable<byte[]> GetAudioStreamAsync([EnumeratorCancellation] CancellationToken ct)
        {
            // Internal buffer for reading from hardware
            byte[] buffer = new byte[_bufferSize];

            while (IsRecording && !ct.IsCancellationRequested)
            {
                int readResult = await Task.Run(() =>
                    _audioRecord.Read(buffer, 0, buffer.Length), ct);

                if (readResult > 0)
                {
                    // Copy data to a fresh array so the next 
                    // loop doesn't overwrite it
                    var chunk = new byte[readResult];
                    Array.Copy(buffer, chunk, readResult);
                    yield return chunk;
                }
            }
        }

        public async Task StopRecording()
        {
            IsRecording = false;

            if (_audioRecord != null)
            {
                if (_audioRecord.RecordingState == RecordState.Recording)
                {
                    _audioRecord.Stop();
                }
                _audioRecord.Release();
                _audioRecord = null;
            }

            await Task.CompletedTask;
        }

        public async Task PlayAudioChunkAsync(byte[] chunk)
        {
            if (_audioTrack == null || _audioTrack.State.Equals(AudioTrackState.Initialized))
            {
                // The fix: Use AudioUsageKind.VoiceCommunication
                var attributes = new AudioAttributes.Builder()
                    .SetUsage(AudioUsageKind.VoiceCommunication)
                    .SetContentType(AudioContentType.Speech)
                    .Build();

                var format = new AudioFormat.Builder()
                    .SetEncoding(Encoding.Pcm16bit)
                    .SetSampleRate(16000)
                    .SetChannelMask(ChannelOut.Mono)
                    .Build();

                int outBufSize = AudioTrack.GetMinBufferSize(16000, ChannelOut.Mono, Encoding.Pcm16bit);

                _audioTrack = new AudioTrack(attributes, format, outBufSize, AudioTrackMode.Stream, 0);
                _audioTrack.Play();
            }

            await Task.Run(() => _audioTrack.Write(chunk, 0, chunk.Length));
        }

        public async Task<bool> CheckAndRequestMicPermissions()
        {
            var status = await Permissions.CheckStatusAsync<Permissions.Microphone>();

            if (status == PermissionStatus.Granted)
                return true;

            status = await Permissions.RequestAsync<Permissions.Microphone>();

            return status == PermissionStatus.Granted;
        }
    }
}
#endif