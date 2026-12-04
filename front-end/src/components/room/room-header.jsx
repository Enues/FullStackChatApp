import { RoomContext } from "@/context/roomContext";
import { useContext, useState } from "react";
import { useNavigate } from "react-router-dom";

export function RoomHeader() {
    const { roomId, setRoomId } = useContext(RoomContext);
    const [copied, setCopied] = useState(false);
    const navigate = useNavigate();

    const copyRoomId = async () => {
        if (!roomId) return;
        try {
            if (navigator.clipboard?.writeText) {
                await navigator.clipboard.writeText(roomId);
                setCopied(true);
                setTimeout(() => setCopied(false), 1500);
            }
        } catch {
            // ignore clipboard errors on non-HTTPS origins
        }
    };

    const leaveRoom = () => {
        try {
            sessionStorage.removeItem("room_id");
        } catch {
            // ignore storage errors
        }
        setRoomId("");
        navigate("/chat", { replace: true });
    };

    return (
        <header className="shrink-0 border-b border-black bg-[#2B2D31] h-[3rem] w-full flex items-center justify-between px-4">
            <section className="flex flex-row items-center gap-4 text-white min-w-0">
                <span role="img" aria-label="globe">#🌍</span>
                <span className="font-semibold">global-chat</span>
                <span className="text-sm text-gray-300 truncate">Room id: {roomId}</span>
                <button
                    type="button"
                    onClick={copyRoomId}
                    className="text-xs px-2.5 py-1 rounded bg-white/10 hover:bg-white/20 text-white transition"
                >
                    {copied ? "Copied!" : "Copy ID"}
                </button>
            </section>
            <button
                type="button"
                onClick={leaveRoom}
                className="text-xs px-3 py-1.5 rounded bg-red-600/80 hover:bg-red-600 text-white font-medium transition shrink-0"
            >
                Leave Room
            </button>
        </header>
    );
}