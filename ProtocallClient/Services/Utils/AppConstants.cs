using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.Services.Utils
{
    public class AppConstants
    {
        public const string API_URL = "https://localhost:5000/api/";

        public AppConstants()
        {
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
