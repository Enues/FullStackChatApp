import { ChatMessages } from "./chat-messages";
import { useContext } from "react";
import { RoomContext, RoomMessagesAndMemmbersContext } from "@/context/roomContext";
import { ChatInput } from "./chat-input";
import { useEffect } from "react";
import { useRef } from "react";
import { webSocketUrl } from "@/lib/api";

export function MainChatArea(){

    const messagesWebSocket = useRef(null)
    const {chatMessages, setChatMessages} = useContext(RoomMessagesAndMemmbersContext)
    const {roomId} = useContext(RoomContext)
    //join room with cookie and room id
    useEffect(() =>{
        const messagesUrl = new URL(webSocketUrl("/api/v1/chat"));
        messagesUrl.searchParams.set("room_id" , roomId);
        const socket = new WebSocket(messagesUrl);
        messagesWebSocket.current = socket;

        socket.onmessage = (msg) => {
            const data = JSON.parse(msg.data);
            setChatMessages(prev => [...prev , {
                                                message:data.message,
                                                name:data.name,
                                                pfp:data.pfp,
                                                key:crypto.randomUUID()}])
        }

        return () => {
            socket.onmessage = null;
            socket.close();
            if (messagesWebSocket.current === socket) {
                messagesWebSocket.current = null;
            }
        };
    }, [roomId, setChatMessages])

    return(
        <div className="flex flex-col justify-between w-full h-[95vh] bg-gradient-to-b from-[#313338] via-gray-[#202124] to-[#313338] ">
            <div className="flex-1 overflow-scroll">
                <ChatMessages chatMessages={chatMessages}/> 
            </div>
                <ChatInput messagesWebSocket={messagesWebSocket}/>
        </div>
    )
}