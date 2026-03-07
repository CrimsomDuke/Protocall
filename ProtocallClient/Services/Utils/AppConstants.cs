using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.Services.Utils
{
    public class AppConstants
    {
        public string API_URL = "http://localhost:5000/api/";
        public string GRPC_URL = "http://localhost:50051";
        public string JWT_TOKEN_LABEL_ = "jwt_token";

        public AppConstants()
        {
            if(DeviceInfo.Platform == DevicePlatform.Android)
            {
                API_URL = "http://10.0.2.2:5000";
            }
        }
    }

    public class Endpoints
    {
        public const string Login = "auth/login";
        public const string Register = "auth/register";
        public const string GetMe = "auth/me";

        public const string MyContacts = "users/me/contacts";
        public const string FrienshipById = "users/friendships";
        public const string UserById = "users/";

        public const string StartCall = "calls/start";
        public const string EndCall = "calls/end";

        public Endpoints()
        {
        }

    }

}
