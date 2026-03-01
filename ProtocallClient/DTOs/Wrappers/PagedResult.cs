using System;
using System.Collections.Generic;
using System.Net;
using System.Text;

namespace ProtocallClient.DTOs.Wrappers
{
    public class PagedResult<T>
    {
        public List<T> Items { get; set; }
        public int TotalItems { get; set; } = 0;
        public int CurrentPage { get; set; } = 1;
        public int PageSize { get; set; } = 20;
        public int TotalPages { get; set; } = 1;

        public bool IsSuccess { get; set; } = true;
        public string ErrorMessage { get; set; } = string.Empty;


        public bool HasError { get => !string.IsNullOrEmpty(ErrorMessage); }
        public HttpStatusCode StatusCode { get; set; }

        public PagedResult(List<T> items, int totalItems, int currentPage, int pageSize)
        {
            Items = items;
            TotalItems = totalItems;
            CurrentPage = currentPage;
            TotalPages = Math.Max(1, (int)Math.Ceiling(totalItems / (double)pageSize));
            PageSize = pageSize;
            ErrorMessage = string.Empty;
            
        }

        public PagedResult()
        {
            Items = new List<T>();
            TotalItems = 0;
            CurrentPage = 1;
            PageSize = 20;
            TotalPages = 1;
            IsSuccess = true;
            ErrorMessage = string.Empty;
        }

        public static PagedResult<T> Success(List<T> items, int totalItems, int currentPage, int pageSize, HttpStatusCode statusCode = HttpStatusCode.OK)
        {
            return new PagedResult<T>(items, totalItems, currentPage, pageSize)
            {
                IsSuccess = true,
                StatusCode = statusCode
            };
        }

        public static PagedResult<T> Failure(string errorMessage, HttpStatusCode statusCode = HttpStatusCode.BadRequest)
        {
            return new PagedResult<T>(new List<T>(), 0, 1, 20)
            {
                IsSuccess = false,
                ErrorMessage = errorMessage,
                StatusCode = statusCode
            };
        }
    }
}
