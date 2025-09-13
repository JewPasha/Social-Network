import './App.css';
import LoginRegisterPage from './pages/LoginRegisterPage';
import { userStore } from './features/User/uStore'
import { useEffect } from 'react';
import { Loading } from './components/Loading';
import { Outlet } from 'react-router-dom';
import { ListUsersAndGroups } from './features/LeftSidebar/LeftSidebar';
import { RightSidebar } from './features/RightSidebar/RightSidebar';
import { MainNavbar } from './components/NavBar/Navbar';
function App() {
  const userId = userStore((state) => state.userId);
  const loading = userStore((state) => state.loading);
  const checkSessionStatus = userStore((state) => state.checkSessionStatus);
  useEffect(() => {
    checkSessionStatus();
  }, [checkSessionStatus]);
  if (loading) {
    return <Loading />
  }
  if (userId > 0) {
    return(
      <div  >
          <MainNavbar />
          <div className='row'>
            <div className='col-2 m-2'><ListUsersAndGroups /></div>
            <div className='col'><Outlet /></div>
            <div className='col-2'><RightSidebar /></div>
          </div>
      </div>
    )
  }else {
    return (
      <LoginRegisterPage />
    )
  }
}
export default App;

