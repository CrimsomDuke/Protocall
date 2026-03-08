using ProtocallClient.Services.Audio;
using ProtocallClient.Services.Notifications;
using ProtocallClient.Services.Repositories;
using ProtocallClient.Services.Utils;
using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.Services
{
    public static class DependencyInjection
    {
        public static void AddServices(this IServiceCollection services)
        {
            services.AddSingleton<AppState>();

            services.AddSingleton<AppConstants>();
            services.AddSingleton<Endpoints>();

            services.AddScoped(sp =>
            {
                var client = new HttpClient();

                var appConstants = new AppConstants();

                client.BaseAddress = new Uri(appConstants.API_URL);
                client.Timeout = TimeSpan.FromSeconds(20);

                return client;
            });

            //repositories
            services.AddScoped<AuthRepository>();
            services.AddScoped<UserRepository>();
            services.AddScoped<CallRepository>();

            //services

#if WINDOWS
            services.AddScoped<IAudioService, WindowsAudioService>();
#elif ANDROID
            services.AddScoped<IAudioService, AndroidAudioService>();
#endif

            services.AddSingleton<CallManager>();
            services.AddSingleton<NotificationService>();

        }
    }
}
