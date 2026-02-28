using ProtocallClient.DTOs.Auth;
using ProtocallClient.DTOs.Users;
using ProtocallClient.Services.Utils;
using System;
using System.Collections.Generic;
using System.Net.Http.Json;
using System.Text;

namespace ProtocallClient.Services.Repositories
{
    public class AuthRepository
    {
        private readonly AppState _appState;
        private readonly HttpClient _httpClient;

        public AuthRepository(AppState appState, HttpClient httpClient)
        {
            _appState = appState;
            _httpClient = httpClient;
            _httpClient.BaseAddress = new Uri(AppConstants.API_URL);
        }

        public async Task<UserDTO> Login(LoginDTO loginDTO)
        {
            var response = await _httpClient.PostAsJsonAsync(Endpoints.Login, loginDTO);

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
            throw new Exception($"Login failed: {error}");
        }

        public async Task<UserDTO> Register(RegisterDTO registerDTO)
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
            throw new Exception($"Registration failed: {error}");
        }

        public async Task<UserDTO> GetMe(string token)
        {
            var request = new HttpRequestMessage(HttpMethod.Get, Endpoints.GetMe);
            request.Headers.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", token);

            var response = await _httpClient.SendAsync(request);

            if(response.IsSuccessStatusCode)
            {
                UserDTO user = await response.Content.ReadFromJsonAsync<UserDTO>();
                return user;
            }

            var error = await response.Content.ReadAsStringAsync();
            throw new Exception(error);
        }

    }
}
