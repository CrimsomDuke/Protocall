using ProtocallClient.Services.Repositories;
using ProtocallClient.Services.Utils;
using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.Services
{
    public  static class DependencyInjection
    {
        public static void AddServices(this IServiceCollection services)
        {
            services.AddSingleton<AppState>();

            services.AddSingleton<AppConstants>();
            services.AddSingleton<Endpoints>();

            //Http Client
            services.AddScoped<HttpClient>();

            //repositories
            services.AddScoped<AuthRepository>();
        }
    }
}
