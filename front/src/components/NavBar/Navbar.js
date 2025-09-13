import { userStore } from "../../features/User/uStore";
import { useNavigate } from "react-router-dom";
import { UnseenCount } from "../UnseenCount";
import Container from 'react-bootstrap/Container';
import Nav from 'react-bootstrap/Nav';
import Navbar from 'react-bootstrap/Navbar';


export const MainNavbar= ()=>{
    const navigate = useNavigate();
    const userId = userStore((state) => state.userId);
    const userName = userStore((state) => state.onLineUser);



    return(
        <Navbar  style={{backgroundSize: "0", backgroundColor: "#d3d3d5"}}  >
            <Container fluid >
                <Navbar.Brand href="/">Home</Navbar.Brand>
           
                <Nav className="me-auto">
                    <Nav.Link href="/group/new">New Group</Nav.Link>
                </Nav>
                <Nav>
                    <Nav.Link href="/notifications"><UnseenCount /></Nav.Link>
                    <Nav.Link  href={'/profile/' + userId}>{userName} profile</Nav.Link>
                        <button
                            className='btn btn-danger '
                            name="Logout"
                            onClick={() => {
                            userStore.getState().logout();
                            navigate('/');
                            }}
                        >
                            Logout
                        </button>
                </Nav>
      
            </Container>
          
        </Navbar>
                     
    )

}