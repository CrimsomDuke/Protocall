using ProtocallClient.DTOs.Auth;
using ProtocallClient.DTOs.Responses;
using ProtocallClient.DTOs.Users;
using ProtocallClient.DTOs.Wrappers;
using ProtocallClient.Services.Utils;
using System;
using System.Collections.Generic;
using System.Net.Http.Json;
using System.Text;

namespace ProtocallClient.Services.Repositories
{
    public class AuthRepository
    {
        private readonly AppConstants _appConstants;
        private readonly AppState _appState;
        private readonly HttpClient _httpClient;

        public AuthRepository(AppState appState, HttpClient httpClient, AppConstants appConstants)
        {
            _appState = appState;
            _httpClient = httpClient;
            _appConstants = appConstants;

            _httpClient.BaseAddress = new Uri(_appConstants.API_URL);
        }

        public async Task<BaseResult<UserDTO>> Login(LoginDTO loginDTO)
        {

            var response = await _httpClient.PostAsJsonAsync(Endpoints.Login, loginDTO);

            var authData = await response.Content.ReadFromJsonAsync<AuthResponse>();
            var token = authData?.Token;

            if (!string.IsNullOrEmpty(token))
            {
                _appState.Token = token;
                // Persistence: Save it so the Guard finds it on next app start
                await SecureStorage.Default.SetAsync("jwt_token", token);
                _appState.Token = token;

                return await GetMe(token);
            }
            var error = await response.Content.ReadAsStringAsync();
            return BaseResult<UserDTO>.Failure($"Login failed: {error}", response.StatusCode);
        }

        public async Task<BaseResult<UserDTO>> Register(RegisterDTO registerDTO)
        {
            var response = await _httpClient.PostAsJsonAsync(Endpoints.Register, registerDTO);
            if(response.IsSuccessStatusCode)
            {
                var token = await response.Content.ReadAsStringAsync();
                _appState.Token = token;
                if(!string.IsNullOrEmpty(token))
                {
                    return await GetMe(token);
                }
            }
            var error = await response.Content.ReadAsStringAsync();
            return BaseResult<UserDTO>.Failure($"Registration failed: {error}", response.StatusCode);
        }

        public async Task<BaseResult<UserDTO>> GetMe(string token)
        {
            var request = new HttpRequestMessage(HttpMethod.Get, Endpoints.GetMe);
            request.Headers.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", token);

            var response = await _httpClient.SendAsync(request);

            if(response.IsSuccessStatusCode)
            {
                UserDTO user = await response.Content.ReadFromJsonAsync<UserDTO>();
                return BaseResult<UserDTO>.Success(user, response.StatusCode);
            }

            var errorResponse = await response.Content.ReadFromJsonAsync<ErrorResponse>();
            return BaseResult<UserDTO>.Failure(errorResponse?.Error ?? "Failed to fetch user data", response.StatusCode);
        }

        private class AuthResponse
        {
            public string Token { get; set; }
        }
    }
}
