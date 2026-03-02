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
        private readonly AppConstants _appConstants;

        public CustomAuthStateProvider(AppState appState, AppConstants constants)
        {
            this.appState = appState;
            _appConstants = constants;
        }

        public async override Task<AuthenticationState> GetAuthenticationStateAsync()
        {
            var token = appState.Token;
            if(string.IsNullOrEmpty(token))
            {
                token = await SecureStorage.GetAsync(_appConstants.JWT_TOKEN_LABEL_);
                appState.Token = (token + string.Empty);
            }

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
