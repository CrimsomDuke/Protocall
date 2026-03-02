using ProtocallClient.DTOs.Entities.Calls;
using ProtocallClient.DTOs.Responses.Entities;
using ProtocallClient.DTOs.Wrappers;
using ProtocallClient.Services.Utils;
using System.Net;
using System.Net.Http.Json;

namespace ProtocallClient.Services.Repositories
{
    public class CallRepository
    {
        private readonly HttpClient _httpClient;
        private readonly AppState _appstate;
    
        public CallRepository(HttpClient httpClient, AppState appState)
        {
            _httpClient = httpClient;
            _appstate = appState;
        }

        public async Task<BaseResult<CallDTO>> StartCall(StartCallRequest startCallRequest)
        {
            string token = _appstate.Token;
            try
            {
                var request = new HttpRequestMessage(HttpMethod.Post, Endpoints.StartCall);
                request.Headers.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", token);
                request.Content = JsonContent.Create(startCallRequest);

                var response = await _httpClient.SendAsync(request);
                var callResponse = await response.Content.ReadFromJsonAsync<BaseResult<CallDTO>>();
                return callResponse;
            }
            catch (Exception ex)
            {
                return BaseResult<CallDTO>.Failure(ex.Message, HttpStatusCode.InternalServerError);
            }
        }

        public async Task<BaseResult<CallDTO>> EndCall(EndCallRequest endCallRequest)
        {
            string token = _appstate.Token;
            try
            {
                var request = new HttpRequestMessage(HttpMethod.Post, Endpoints.EndCall);
                request.Headers.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", token);
                request.Content = JsonContent.Create(endCallRequest);

                var response = await _httpClient.SendAsync(request);
                var callResponse = await response.Content.ReadFromJsonAsync<BaseResult<CallDTO>>();
                return callResponse;
            }
            catch (Exception ex)
            {
                return BaseResult<CallDTO>.Failure(ex.Message, HttpStatusCode.InternalServerError);
            }
        }

    }
}
