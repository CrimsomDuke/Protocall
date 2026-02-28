using Microsoft.AspNetCore.Components.Authorization;
using Microsoft.Extensions.Logging;
using MudBlazor.Services;
using ProtocallClient.Providers;
using ProtocallClient.Services;
using ProtocallClient.Services.Utils;
using System.Runtime.Versioning;
namespace ProtocallClient
{
    public static class MauiProgram
    {
        [SupportedOSPlatform("android")]
        [SupportedOSPlatform("ios")]
        [SupportedOSPlatform("windows10.0.19041.0")]
        public static MauiApp CreateMauiApp()
        {
            var builder = MauiApp.CreateBuilder();
            builder
                .UseMauiApp<App>()
                .ConfigureFonts(fonts =>
                {
                    fonts.AddFont("OpenSans-Regular.ttf", "OpenSansRegular");
                });

            //handling custom authentication state provider (jwt token management)
            builder.Services.AddAuthorizationCore();
            builder.Services.AddSingleton<AuthenticationStateProvider, CustomAuthStateProvider>();

            builder.Services.AddLocalization();
            builder.Services.AddMauiBlazorWebView();
            builder.Services.AddMudServices();

            builder.Services.AddServices();

#if DEBUG
    		builder.Services.AddBlazorWebViewDeveloperTools();
    		builder.Logging.AddDebug();
#endif

            return builder.Build();
        }
    }
}
