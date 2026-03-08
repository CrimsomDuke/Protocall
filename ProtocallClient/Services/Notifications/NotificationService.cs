using Grpc.Core;
using Protocall.Generated.Grains;
using Microsoft.AspNetCore.Components;
using MudBlazor;
using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.Services.Notifications
{
    public class NotificationService
    {
        private readonly CallService.CallServiceClient _client;
        private readonly CallManager _callManager; // Inject the manager
        private readonly ISnackbar _snackbar;
        private readonly NavigationManager _nav;

        public NotificationService(
            CallService.CallServiceClient client,
            CallManager callManager,
            ISnackbar snackbar,
            NavigationManager nav)
        {
            _client = client;
            _callManager = callManager;
            _snackbar = snackbar;
            _nav = nav;
        }

        public async Task StartListeningAsync(CancellationToken ct)
        {
            try
            {
                using var call = _client.SubscribeNotifications(new Empty(), cancellationToken: ct);

                await foreach (var note in call.ResponseStream.ReadAllAsync(ct))
                {
                    switch (note.Type)
                    {
                        case "INCOMING_CALL":
                            HandleIncomingCall(note);
                            break;

                        case "CALL_ENDED":
                            // THE CRITICAL PART: Force the UI and Hardware to stop
                            await _callManager.LeaveCall();
                            _snackbar.Add("The call was ended by the other user.", Severity.Info);
                            _nav.NavigateTo("/my-contacts");
                            break;
                    }
                }
            }
            catch (Exception ex)
            {
                Console.WriteLine($"Notification Stream Lost: {ex.Message}");
            }
        }

        private void HandleIncomingCall(Notification note)
        {
            _snackbar.Add($"Incoming call from {note.Message}", Severity.Success, config => {
                config.Action = "ANSWER";
                config.OnClick = snackbar => {
                    _nav.NavigateTo($"/call-setup/{note.CallCode}");
                    return Task.CompletedTask;
                };
            });
        }
    }
}
