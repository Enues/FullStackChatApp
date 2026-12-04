import { ChatMembers } from "@/components/room/chat-members";
import { MainChatArea } from "@/components/room/main-chat-area";
import { RoomHeader } from "@/components/room/room-header";
import { RoomContext, RoomMessagesAndMemmbersContext } from "@/context/roomContext";
import { apiUrl } from "@/lib/api";
import { useContext, useEffect, useState } from "react";
import { Navigate, useNavigate } from "react-router-dom";

export default function ChatRoomPage() {
    const { roomId, setRoomId } = useContext(RoomContext);
    const [verifiedRoomId, setVerifiedRoomId] = useState(null);
    const navigate = useNavigate();

    useEffect(() => {
        if (!roomId) return;

        let cancelled = false;

        const checkUrl = new URL(apiUrl("/api/v1/room/exists"));
        checkUrl.searchParams.set("room_id", roomId);

        fetch(checkUrl, { credentials: "include" })
            .then((resp) => {
                if (cancelled) return;
                if (resp.ok) {
                    setVerifiedRoomId(roomId);
                    return;
                }
                if (resp.status === 401) {
                    navigate("/", { replace: true });
                    return;
                }
                try {
                    sessionStorage.removeItem("room_id");
                } catch {
                    // ignore storage errors
                }
                setRoomId("");
                navigate("/chat", { replace: true });
            })
            .catch(() => {
                if (!cancelled) {
                    // Let WebSocket handle transient network outages if server is temporarily unreachable.
                    setVerifiedRoomId(roomId);
                }
            });

        return () => {
            cancelled = true;
        };
    }, [roomId, setRoomId, navigate]);

    if (!roomId) {
        return <Navigate to="/chat" replace />;
    }

    if (verifiedRoomId !== roomId) {
        return (
            <div className="flex h-screen w-screen items-center justify-center bg-[#313338] text-white">
                <p>Joining room...</p>
            </div>
        );
    }

    return <ActiveChatRoom key={roomId} />;
}

function ActiveChatRoom() {
    const [roomMembers, setRoomMembers] = useState([]);
    const [chatMessages, setChatMessages] = useState([]);

    return (
        <RoomMessagesAndMemmbersContext.Provider value={{ roomMembers, setRoomMembers, chatMessages, setChatMessages }}>
            <div className="flex flex-col h-screen w-screen overflow-hidden">
                <RoomHeader />
                <div className="flex flex-row flex-1 min-h-0">
                    <MainChatArea />
                    <ChatMembers />
                </div>
            </div>
        </RoomMessagesAndMemmbersContext.Provider>
    );
}
