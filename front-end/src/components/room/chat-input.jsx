import { RoomContext } from "@/context/roomContext";
import { useContext, useState } from "react";

export function ChatInput({ messagesWebSocket }) {
    const [message, setMessage] = useState("");
    const { name, pfp } = useContext(RoomContext);

    const registerInput = (event) => {
        setMessage(event.target.value);
    };

    const keyEvent = (event) => {
        if (event.key === "Enter") {
            event.preventDefault();
            sendMessage();
        }
    };

    const sendMessage = () => {
        const trimmed = message.trim();
        if (!trimmed) return;
        if (!messagesWebSocket.current || messagesWebSocket.current.readyState !== WebSocket.OPEN) {
            console.warn("WebSocket not connected, cannot send message");
            return;
        }
        messagesWebSocket.current.send(JSON.stringify({ message: trimmed, name, pfp }));
        setMessage("");
    };

    return (
        <div className="shrink-0 flex flex-row items-center justify-center gap-4 px-4 pb-6 pt-2">
            <input
                type="text"
                maxLength={2000}
                placeholder="Send a message..."
                onChange={registerInput}
                onKeyDown={keyEvent}
                value={message}
                className="max-w-2xl flex-1 bg-white/90 text-black rounded-xl py-2 px-4 shadow-inner placeholder-gray-500"
            />
            <button
                type="button"
                className="bg-gradient-to-r from-indigo-500 to-purple-500 text-white font-semibold px-5 py-2 rounded-xl shadow-md hover:from-indigo-600 hover:to-purple-600 transition"
                onClick={sendMessage}
            >
                Send
            </button>
        </div>
    );
}
