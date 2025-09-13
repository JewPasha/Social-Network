import { profileStore } from "./store"
import { useEffect, useState } from 'react';
import { useParams } from "react-router-dom";
import { userStore } from "../User/uStore";
import { FollowUnfollow } from "./FollowUnfollow";
import { getFollowerStatus } from "./service";
import Tab from 'react-bootstrap/Tab';
import Tabs from 'react-bootstrap/Tabs';
import { ProfileFollowers } from "./ProfileFollowers";
import { ProfileFollows } from "./ProfileFollows";
import { PostContainer } from "../Posts/PostContainer";



export const Profile = () => {
  const [isFollower, setFollowerStatus] = useState(false);
  const userId = userStore((state) => state.userId);
  const { id } = useParams()
  const [profile , setProfile] = useState({
        id: 0,
        loading: false,
        email: "",
        username: "",
        nickname: "",
        first_name: "",
        last_name: "",
        birthday: "",
        about_me: "",
        image_path: "",
        public: 0,
    });
   
   
    const loadProfile = async () => {
      const prof = await profileStore.getState().getProfileAsync(Number(id));
      setProfile(prof);
    };
  
    useEffect(() => {
      loadProfile();
    }, [id]);

    useEffect(() => {
      getFollowerStatus({ user_id: profile.id }).then((response) => {
        response.status === 1
          ? setFollowerStatus(true)
          : setFollowerStatus(false);
      });
    }, [profile]);

   return(
    <div>
          <div className="card mt-2 mb-3" >
            <div className="row g-0">
              <div className="col-md-4">
                <img  
                  src={'/images/' + profile.image_path }  
                  className="img-fluid rounded-start" 
                  alt="" 
                  onError={e => {
                    e.currentTarget.src = '/logo192.png'
                   }}
                />
              </div>
              <div className="col-md-8">
                <div className="card-body">
                <h5 className="card-title">{profile.username}</h5>
                <div>Email: {profile.email}</div>
                <div>First name: {profile.first_name}</div>
                <div>Last name: {profile.last_name}</div>
                <div>Nickname: {profile.nickname}</div>
                <div>Birthday: {new Date(profile.birthday).toLocaleDateString('ee')}</div>
                <div>About me: {profile.about_me}</div>
                </div>
              </div>
            </div>
          </div>

            <hr></hr>
            <div>
              <FollowUnfollow
                userId={userId}
                profile={profile}
              />
            </div>
            <hr></hr>
            <div>
              {profile.public != 1 && profile.id != userId && !isFollower ?(
                <div>This profile is private</div>
              ):(
                <div>
                  <Tabs
                    defaultActiveKey="posts"
                    id="fill-tab-example"
                    className="mb-3 text-success"
                    fill
                    
                  >
                    <Tab eventKey="posts" title="Posts" >
                    <PostContainer
                        parent={0}
                        group={0}
                        userId={Number(id)}
                        key={Number(id)}
                        editor={false}
                    />
                    </Tab>
                    <Tab eventKey="followers" title="Followed "  >
                      <ProfileFollowers user_id={profile.id} key={profile.id}/>
                    </Tab>
                    <Tab eventKey="longer-tab" title="Following">
                      <ProfileFollows user_id={profile.id} key={profile.id}/>
                    </Tab>
                  </Tabs>
                </div>
                
              )}
              
            </div>
    </div>
   );

}