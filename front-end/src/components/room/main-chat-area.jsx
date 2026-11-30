import { ChatMessages } from "./chat-messages";
import { useContext } from "react";
import { RoomContext, RoomMessagesAndMemmbersContext } from "@/context/roomContext";
import { ChatInput } from "./chat-input";
import { useEffect } from "react";
import { useRef } from "react";
import { webSocketUrl } from "@/lib/api";
import { useNavigate } from "react-router-dom";
import dayjs from "dayjs";

export function MainChatArea(){

    const messagesWebSocket = useRef(null)
    const {chatMessages, setChatMessages} = useContext(RoomMessagesAndMemmbersContext)
    const {roomId} = useContext(RoomContext)
    const navigate = useNavigate()

    //join room with cookie and room id
    useEffect(() =>{
        // Guard: if no room ID, redirect back to chat lobby.
        if (!roomId) {
            navigate("/chat", { replace: true });
            return;
        }

        let reconnectTimer = null;
        let reconnectAttempt = 0;
        let unmounted = false;

        function connect() {
            if (unmounted) return;

            const messagesUrl = new URL(webSocketUrl("/api/v1/chat"));
            messagesUrl.searchParams.set("room_id", roomId);
            const socket = new WebSocket(messagesUrl);
            messagesWebSocket.current = socket;

            socket.onopen = () => {
                reconnectAttempt = 0;
            };

            socket.onmessage = (msg) => {
                const data = JSON.parse(msg.data);
                setChatMessages(prev => [...prev, {
                    message: data.message,
                    name: data.name,
                    pfp: data.pfp,
                    timestamp: dayjs().format('HH:mm:ss'),
                    key: crypto.randomUUID()
                }]);
            };

            socket.onerror = (err) => {
                console.error("Chat WebSocket error:", err);
            };

            socket.onclose = () => {
                if (unmounted) return;
                // Bounded exponential backoff reconnection.
                const delay = Math.min(1000 * Math.pow(2, reconnectAttempt), 30000);
                reconnectAttempt++;
                reconnectTimer = setTimeout(connect, delay);
            };
        }

        connect();

        return () => {
            unmounted = true;
            if (reconnectTimer) clearTimeout(reconnectTimer);
            if (messagesWebSocket.current) {
                messagesWebSocket.current.onmessage = null;
                messagesWebSocket.current.onclose = null;
                messagesWebSocket.current.onerror = null;
                messagesWebSocket.current.close();
                messagesWebSocket.current = null;
            }
        };
    }, [roomId, setChatMessages, navigate])

    return(
        <div className="flex flex-col justify-between w-full h-[95vh] bg-gradient-to-b from-[#313338] via-gray-[#202124] to-[#313338] ">
            <div className="flex-1 overflow-scroll">
                <ChatMessages chatMessages={chatMessages}/>
            </div>
                <ChatInput messagesWebSocket={messagesWebSocket}/>
        </div>
    )
}
