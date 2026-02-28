using System;
using System.Collections.Generic;
using System.Text;

using System.Security.Claims;
using Microsoft.AspNetCore.Components.Authorization;
using ProtocallClient.Services.Utils;

namespace ProtocallClient.Providers
{
    public class CustomAuthStateProvider : AuthenticationStateProvider
    {
        private readonly AppState appState;

        public CustomAuthStateProvider(AppState appState)
        {
            this.appState = appState;
        }

        public async override Task<AuthenticationState> GetAuthenticationStateAsync()
        {
            var token = appState.Token;

            if(string.IsNullOrEmpty(token))
            {
                var anonymous = new ClaimsIdentity();
                return new AuthenticationState(new ClaimsPrincipal(anonymous));
            }

            var claims = new[] { new Claim(ClaimTypes.Name, "User") };
            var identity = new ClaimsIdentity(claims, "jwt_auth_type");
            var user = new ClaimsPrincipal(identity);

            return new AuthenticationState(user);
        }

        public void NotifyUserAuthentication() => NotifyAuthenticationStateChanged(GetAuthenticationStateAsync());
    }
}
