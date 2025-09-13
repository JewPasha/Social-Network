import React from 'react';
import ReactDOM from 'react-dom/client';
import { BrowserRouter, Routes, Route} from "react-router-dom"
import './index.css';
import App from './App';
import Posts from './pages/Posts';
import 'bootstrap/dist/css/bootstrap.min.css'
import Chat from './pages/Chat';
import 'bootstrap/dist/css/bootstrap.css';
import UserProfile from './pages/UserProfile';
import { MakeNewGroup } from './features/Group/MakeGroup';
import GroupPage from './pages/GroupPage';
import NotificationsPage from './pages/NotificationsPage';
const root = ReactDOM.createRoot(
  document.getElementById('root')
);
root.render(
  <React.StrictMode>
   <BrowserRouter>
      <Routes>
        <Route path="/" element={<App />}>
          <Route index element={<Posts />} />
          <Route path="chat/:id" element={<Chat />} />
          <Route path="profile/:id" element={<UserProfile />} />
          <Route path="group/new" element={<MakeNewGroup />} /> 
          <Route path="group/:id" element={<GroupPage />} />
          <Route path="notifications" element={<NotificationsPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  </React.StrictMode>
);

