import './App.css'
import ChatPage from './pages/chatPage';
import LoginPage from './pages/loginPage'
import Auth from './components/Auth'

import { createBrowserRouter, Navigate, RouterProvider } from "react-router-dom";
import { useState } from 'react';
import { RoomContext } from './context/roomContext';
import ChatRoomPage from './pages/chatRoomPage';
import SignInPage from './pages/signInPage';

//before displaying anything get cookie and ask server if it is valid
//if cookie is valid redirect to chat
//else redirect to log Page


const router = createBrowserRouter([
  { path: "/", element: <LoginPage /> },
  { path: "/signin", element: <SignInPage /> },
  {
    element: <Auth />,
    errorElement: <Navigate to="/" replace />,
    children: [
      { path: "/chat", element: <ChatPage /> },
      { path: "/chat/room", element: <ChatRoomPage /> },
    ],
  },
  { path: "*", element: <Navigate to="/" replace /> },
])

function getInitialRoomId() {
  try {
    return sessionStorage.getItem("room_id") || ""
  } catch {
    return ""
  }
}

function App() {
  const [roomId, setRoomId] = useState(getInitialRoomId)
  const [name, setName] = useState("guest")
  const [pfp, setPfp] = useState("")

  return (
    <RoomContext.Provider value={{ roomId, setRoomId, name, setName, pfp, setPfp }}>
      <RouterProvider router={router} />
    </RoomContext.Provider>
  )
}

export default App
