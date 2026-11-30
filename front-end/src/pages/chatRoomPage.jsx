import { ChatMembers } from "@/components/room/chat-members";
import { MainChatArea } from "@/components/room/main-chat-area";
import { RoomHeader } from "@/components/room/room-header";
import { RoomContext, RoomMessagesAndMemmbersContext } from "@/context/roomContext";
import { useContext, useEffect, useState } from "react";



export default function ChatRoomPage(){

    const { roomId, setRoomId } = useContext(RoomContext)
    const [roomMembers , setRoomMembers] =  useState([])
    const [chatMessages , setChatMessages] = useState([])

    // Restore roomId from sessionStorage on mount (e.g., after page refresh).
    useEffect(() => {
        if (!roomId) {
            const stored = sessionStorage.getItem("room_id");
            if (stored) {
                setRoomId(stored);
            }
        }
    }, [roomId, setRoomId]);


    return (
        <RoomMessagesAndMemmbersContext.Provider value={{roomMembers , setRoomMembers , chatMessages , setChatMessages}}>
            <RoomHeader />
            <div className="flex flex-row h-[95vh]">
                <MainChatArea />
                <ChatMembers />
            </div>
        </RoomMessagesAndMemmbersContext.Provider>


    )
}
