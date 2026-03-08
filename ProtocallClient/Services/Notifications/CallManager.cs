using Google.Protobuf;
using Grpc.Core;
using Protocall.Generated.Grains;
using ProtocallClient.Services.Audio;
using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.Services.Notifications
{
    public class CallManager
    {
        private readonly IAudioService _audioService;
        private CancellationTokenSource _ctsSource;
        private CallService.CallServiceClient _grpcClient;

        public bool IsCallActive { get; private set; }
        public event Action OnCallStateChanged;

        public CallManager(CallService.CallServiceClient grpClient, IAudioService audioService)
        {
            _grpcClient = grpClient;
            _audioService = audioService;
        }

        public async Task StartCallAsync(long callId, long myUserId)
        {
            if (IsCallActive) return;

            _ctsSource = new CancellationTokenSource();
            IsCallActive = true;
            OnCallStateChanged?.Invoke();

            try
            {
                // 1. Open the Bi-Directional Stream to Go
                using var stream = _grpcClient.StreamAudio(cancellationToken: _ctsSource.Token);

                // 2. Wake up the Microphone
                await _audioService.StartRecording();

                // 3. The Producer Task (Mic -> Network)
                var sendTask = Task.Run(async () =>
                {
                    try
                    {
                        await foreach (var chunk in _audioService.GetAudioStreamAsync(_ctsSource.Token))
                        {
                            var packet = new AudioPacket
                            {
                                CallId = callId,
                                SenderId = myUserId,
                                Data = ByteString.CopyFrom(chunk)
                            };
                            await stream.RequestStream.WriteAsync(packet);
                        }
                        await stream.RequestStream.CompleteAsync();
                    }
                    catch (OperationCanceledException) {  }
                }, _ctsSource.Token);

                // 4. The Consumer Task (Network -> Speakers)
                var receiveTask = Task.Run(async () =>
                {
                    try
                    {
                        await foreach (var response in stream.ResponseStream.ReadAllAsync(_ctsSource.Token))
                        {
                            // Direct pcm bytes to your audio driver
                            await _audioService.PlayAudioChunkAsync(response.Data.ToByteArray());
                        }
                    }
                    catch (OperationCanceledException) {  }
                }, _ctsSource.Token);

                // Wait for the tasks to finish or be cancelled
                await Task.WhenAll(sendTask, receiveTask);
            }
            catch (Exception ex)
            {
                Console.WriteLine($"System Call Error: {ex.Message}");
                throw;
            }
            finally
            {
                await Cleanup();
            }
        }

        public async Task LeaveCall()
        {
            _ctsSource?.Cancel();
            await Cleanup();
        }

        private async Task Cleanup()
        {
            if (!IsCallActive) return;

            await _audioService.StopRecording();
            IsCallActive = false;
            OnCallStateChanged?.Invoke();
        }
       
    }
}
