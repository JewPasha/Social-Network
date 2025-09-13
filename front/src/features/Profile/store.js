import { create } from "zustand"
import { getUserProfile } from "./service"
import { devtools } from "zustand/middleware"

export const profileStore = create()(
  devtools((set, get) => ({
    profiles: [],
    loading: [],
    setProfile: newProfile => {
      set(state => ({
        profiles: get().profiles.map(p => {
          if (p.id === newProfile.id) {
            return newProfile
          }
          return p
        })
      }))
    },
    getProfile: id => {
      if (get().loading.includes(id)) {
        return {
          id: 0,
          loading: true,
          email: "",
          username: "",
          nickname: "",
          first_name: "",
          last_name: "",
          birthday: "",
          about_me: "",
          image_path: "",
          public: 0
        }
      } else {
        const profile = get().profiles.find(p => p.id === id)
        if (!profile) {
          set(state => ({ loading: [...state.loading, id] }))
          getUserProfile(id).then(profile => {
            if (typeof profile !== undefined) {
              set(state => ({ profiles: [...get().profiles, profile] }))
              set(state => ({
                loading: [...state.loading.filter(l => l != id)]
              }))
            }
          })
          return {
            id: 0,
            loading: true,
            email: "",
            username: "",
            nickname: "",
            first_name: "",
            last_name: "",
            birthday: "",
            about_me: "",
            image_path: "",
            public: 0
          }
        } else {
          return profile
        }
      }
    },
    getProfileAsync: async id => {
      const profile = get().profiles.find(p => p.id === id)
      if (!profile) {
        const fetchedProfile = await getUserProfile(id)
        set(state => ({ profiles: [...state.profiles, fetchedProfile] }))
        return fetchedProfile
      } else {
        return profile
      }
    }
  }))
)
