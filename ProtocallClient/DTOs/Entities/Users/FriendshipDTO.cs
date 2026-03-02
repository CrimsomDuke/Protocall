using System;
using System.Collections.Generic;
using System.Text;

namespace ProtocallClient.DTOs.Users
{
    public class FriendshipDTO
    {
        public int ID { get; set; }
        public int UserID { get; set; }
        public UserDTO User { get; set; }
        public int FriendID { get; set; }
        public UserDTO Friend { get; set; }

        public FriendshipDTO()
        {

        }


    }
}
