using System;
using System.Collections.Generic;
using System.Net;
using System.Text;
using System.Text.Json.Serialization;

namespace ProtocallClient.DTOs.Wrappers
{
    public class BaseResult<T>
    {

        [JsonPropertyName("result")]
        public T? Result { get; set; }
        [JsonPropertyName("error_message")]
        public string ErrorMessage { get; set; } = string.Empty;
        public HttpStatusCode StatusCode { get; set; }
        public bool HasError { get { return !string.IsNullOrEmpty(ErrorMessage); } }
                
        public BaseResult(T? value, string errorMessage, HttpStatusCode statusCode)
        {
            Result = value;
            ErrorMessage = errorMessage;
            StatusCode = statusCode;
        }

        public static BaseResult<T> Success(T value, HttpStatusCode statusCode = HttpStatusCode.OK)
        {
                return new BaseResult<T>(value, string.Empty, statusCode);
        }

        public static BaseResult<T> Failure(string errorMessage, HttpStatusCode statusCode = HttpStatusCode.BadRequest)
        {
                return new BaseResult<T>(default(T), errorMessage, statusCode);
        }


        public BaseResult()
        {
        }

    }
}
