using ProtocallClient.DTOs.Auth;
using ProtocallClient.DTOs.Responses;
using ProtocallClient.DTOs.Users;
using ProtocallClient.DTOs.Wrappers;
using ProtocallClient.Services.Utils;
using System;
using System.Collections.Generic;
using System.Diagnostics;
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
        }

        public async Task<BaseResult<UserDTO>> Login(LoginDTO loginDTO)
        {
            try
            {
                var response = await _httpClient.PostAsJsonAsync(Endpoints.Login, loginDTO);

                if (response.IsSuccessStatusCode)
                {
                    var authData = await response.Content.ReadFromJsonAsync<AuthResponse>();
                    var token = authData?.Token;

                    if (!string.IsNullOrEmpty(token))
                    {
                        await SecureStorage.Default.SetAsync(_appConstants.JWT_TOKEN_LABEL_, token);
                        _appState.Token = token;
                        var user = await GetMe(token);

                        _appState.Username = user.Result!.Username;
                        _appState.UserId = user.Result!.Id;

                        return user;

                    }
                    return BaseResult<UserDTO>.Failure("Token was empty", response.StatusCode);
                }
                else
                {
                    var error = await response.Content.ReadFromJsonAsync<ErrorResponse>();
                    return BaseResult<UserDTO>.Failure(error?.Error ?? "Login failed", response.StatusCode);
                }
            }
            catch (Exception ex)
            {
                return BaseResult<UserDTO>.Failure($"An error occurred during login: {ex.Message}", System.Net.HttpStatusCode.InternalServerError);
            }
        }

        public async Task<BaseResult<UserDTO>> Register(RegisterDTO registerDTO)
        {
            try
            {
                var response = await _httpClient.PostAsJsonAsync(Endpoints.Register, registerDTO);
                if (response.IsSuccessStatusCode)
                {
                    var token = await response.Content.ReadFromJsonAsync<AuthResponse>();
                    _appState.Token = token.Token;
                    var authData = await response.Content.ReadFromJsonAsync<AuthResponse>();
                    await SecureStorage.Default.SetAsync(_appConstants.JWT_TOKEN_LABEL_, token.Token);

                    if (!string.IsNullOrEmpty(token.Token))
                    {
                        return await GetMe(token.Token);
                    }
                }
                var error = await response.Content.ReadFromJsonAsync<ErrorResponse>();
                return BaseResult<UserDTO>.Failure($"Registration failed: {error}", response.StatusCode);
            }
            catch(Exception ex)
            {
                return BaseResult<UserDTO>.Failure($"An error occurred during registration: {ex.Message}", System.Net.HttpStatusCode.InternalServerError);
            }
        }

        public async Task<BaseResult<UserDTO>> GetMe(string token)
        {
            try
            {
                var request = new HttpRequestMessage(HttpMethod.Get, Endpoints.GetMe);
                request.Headers.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", token);

                var response = await _httpClient.SendAsync(request);

                if (response.IsSuccessStatusCode)
                {
                    UserDTO user = await response.Content.ReadFromJsonAsync<UserDTO>();
                    return BaseResult<UserDTO>.Success(user, response.StatusCode);
                }

                var errorResponse = await response.Content.ReadFromJsonAsync<ErrorResponse>();
                return BaseResult<UserDTO>.Failure(errorResponse?.Error ?? "Failed to fetch user data", response.StatusCode);

            }
            catch (Exception ex)
            {
                Console.WriteLine($"Error in GetMe: {ex.Message}");
                return BaseResult<UserDTO>.Failure("An error occurred while fetching user data.", System.Net.HttpStatusCode.InternalServerError);
            }
        }

        public async Task Logout()
        {
            SecureStorage.Default.Remove(_appConstants.JWT_TOKEN_LABEL_);
            _appState.Token = null;
            _appState.Username = null;
            _appState.UserId = 0;
        }

        private class AuthResponse
        {
            public string Token { get; set; }
        }
    }
}
