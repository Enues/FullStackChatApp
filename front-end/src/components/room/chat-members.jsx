import { RoomContext, RoomMessagesAndMemmbersContext } from "@/context/roomContext"
import { useContext } from "react"
import { ChatMemberBox } from "./chat-member-box"
import { useEffect } from "react"
import { useRef } from "react"
import { webSocketUrl } from "@/lib/api"

export function ChatMembers(){

    const membersWebSocket = useRef(null)
    const {roomId} = useContext(RoomContext)
    const {roomMembers , setRoomMembers} = useContext(RoomMessagesAndMemmbersContext)

    //join room with cookie and room id
    useEffect(() =>{
        // Guard: if no room ID, don't try to connect.
        if (!roomId) return;

        let reconnectTimer = null;
        let reconnectAttempt = 0;
        let unmounted = false;

        function connect() {
            if (unmounted) return;

            const membersUrl = new URL(webSocketUrl("/api/v1/chat/members"));
            membersUrl.searchParams.set("room_id", roomId);
            const socket = new WebSocket(membersUrl);
            membersWebSocket.current = socket;

            socket.onopen = () => {
                reconnectAttempt = 0;
            };

            socket.onmessage = (msg) =>{
                const data = JSON.parse(msg.data);
                setRoomMembers(Array.isArray(data.members) ? data.members : []);
            };

            socket.onerror = (err) => {
                console.error("Members WebSocket error:", err);
            };

            socket.onclose = () => {
                if (unmounted) return;
                const delay = Math.min(1000 * Math.pow(2, reconnectAttempt), 30000);
                reconnectAttempt++;
                reconnectTimer = setTimeout(connect, delay);
            };
        }

        connect();

        return () => {
            unmounted = true;
            if (reconnectTimer) clearTimeout(reconnectTimer);
            if (membersWebSocket.current) {
                membersWebSocket.current.onmessage = null;
                membersWebSocket.current.onclose = null;
                membersWebSocket.current.onerror = null;
                membersWebSocket.current.close();
                membersWebSocket.current = null;
            }
        };
    }, [roomId, setRoomMembers])

    return (
        <div className="h-full w-[16rem] b-l b-black b-solid flex flex-col text-white border-l border-black
                        pl-4 bg-gradient-to-b from-[#313338] via-gray-[#202124] to-[#313338] ">
            <span className="mb-9 border-b border-black pb-4">Chat Members Are </span>
            {
                roomMembers.map((roomMember) => {
                    return (<ChatMemberBox key={roomMember.id ?? roomMember.name} roomMember={roomMember}/>
                    )})}
        </div>
    )
}
