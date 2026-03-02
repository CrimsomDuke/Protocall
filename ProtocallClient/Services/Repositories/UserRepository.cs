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
    public class UserRepository
    {
        private readonly AppConstants _appConstants;
        private readonly AppState _appState;
        private readonly HttpClient _httpClient;

        public UserRepository(AppState appState, HttpClient httpClient, AppConstants appConstants)
        {
            _appState = appState;
            _httpClient = httpClient;
            _appConstants = appConstants;
        }

        public async Task<PagedResult<UserDTO>> GetMyContacts()
        {
            string token = _appState.Token;

            try
            {
                var request = new HttpRequestMessage(HttpMethod.Get, Endpoints.MyContacts);
                request.Headers.Add("Authorization", $"Bearer {token}");

                var response = await _httpClient.SendAsync(request);

                if (response.IsSuccessStatusCode)
                {
                    PagedResult<UserDTO> result = await response.Content.ReadFromJsonAsync<PagedResult<UserDTO>>();
                    result.StatusCode = response.StatusCode;

                    return result;
                }

                var error = await response.Content.ReadFromJsonAsync<ErrorResponse>();
                return PagedResult<UserDTO>.Failure($"Failed to get contacts: {error?.Error ?? "Unknown error"}", response.StatusCode);
            }
            catch (Exception ex)
            {
                return PagedResult<UserDTO>.Failure($"Error while getting contacts: {ex.Message}", System.Net.HttpStatusCode.InternalServerError);
            }
        }

        public async Task<BaseResult<FriendshipDTO>> AddFriend(string email)
        {
            string token = _appState.Token;
            try
            {
                var request = new HttpRequestMessage(HttpMethod.Post, Endpoints.MyContacts);
                request.Headers.Add("Authorization", $"Bearer {token}");
                request.Content = JsonContent.Create(new { Email = email });

                var response = await _httpClient.SendAsync(request);

                BaseResult<FriendshipDTO> result = await response.Content.ReadFromJsonAsync<BaseResult<FriendshipDTO>>();
                result.StatusCode = response.StatusCode;
                return result;
            }
            catch(Exception ex)
            {
                return BaseResult<FriendshipDTO>.Failure($"Error while adding friend: {ex.Message}", System.Net.HttpStatusCode.InternalServerError);
            }
        }

        public async Task<BaseResult<UserDTO>> GetByIdAsync(int userId)
        {
            string token = _appState.Token;
            try
            {
                var request = new HttpRequestMessage(HttpMethod.Get, $"{Endpoints.UserById}{userId}");
                request.Headers.Add("Authorization", $"Bearer {token}");
                var response = await _httpClient.SendAsync(request);

                BaseResult<UserDTO> result = await response.Content.ReadFromJsonAsync<BaseResult<UserDTO>>();
                result.StatusCode = response.StatusCode;
                return result;
            }
            catch (Exception ex)
            {
                return BaseResult<UserDTO>.Failure($"Error while getting user by id: {ex.Message}", System.Net.HttpStatusCode.InternalServerError);
            }
        }
    }
}
