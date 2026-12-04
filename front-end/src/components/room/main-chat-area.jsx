import { ChatMessages } from "./chat-messages";
import { useContext, useEffect, useRef } from "react";
import { RoomContext, RoomMessagesAndMemmbersContext } from "@/context/roomContext";
import { ChatInput } from "./chat-input";
import { apiUrl, webSocketUrl } from "@/lib/api";
import { useNavigate } from "react-router-dom";
import dayjs from "dayjs";

function generateMessageId() {
    if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
        return crypto.randomUUID();
    }
    return `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

export function MainChatArea() {
    const messagesWebSocket = useRef(null);
    const { chatMessages, setChatMessages } = useContext(RoomMessagesAndMemmbersContext);
    const { roomId, setRoomId } = useContext(RoomContext);
    const navigate = useNavigate();

    // Join room with cookie and room id.
    useEffect(() => {
        if (!roomId) {
            navigate("/chat", { replace: true });
            return;
        }

        let reconnectTimer = null;
        let reconnectAttempt = 0;
        let unmounted = false;

        async function scheduleReconnectOrRedirect() {
            if (unmounted) return;

            try {
                const checkUrl = new URL(apiUrl("/api/v1/room/exists"));
                checkUrl.searchParams.set("room_id", roomId);
                const resp = await fetch(checkUrl, { credentials: "include" });
                if (unmounted) return;

                if (resp.status === 401) {
                    navigate("/", { replace: true });
                    return;
                }
                if (resp.status === 404) {
                    try {
                        sessionStorage.removeItem("room_id");
                    } catch {
                        // ignore storage errors
                    }
                    setRoomId("");
                    navigate("/chat", { replace: true });
                    return;
                }
            } catch {
                // Network temporarily down; fall through to backoff retry.
            }

            if (unmounted) return;
            const delay = Math.min(1000 * Math.pow(2, reconnectAttempt), 30000);
            reconnectAttempt++;
            reconnectTimer = setTimeout(connect, delay);
        }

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
                try {
                    const data = JSON.parse(msg.data);
                    if (!data || typeof data.message !== "string") return;
                    setChatMessages((prev) => [
                        ...prev,
                        {
                            message: data.message,
                            name: data.name || "Unknown",
                            pfp: data.pfp || "",
                            timestamp: dayjs().format("HH:mm:ss"),
                            key: generateMessageId(),
                        },
                    ]);
                } catch (err) {
                    console.error("Failed to parse chat message:", err);
                }
            };

            socket.onerror = (err) => {
                console.error("Chat WebSocket error:", err);
            };

            socket.onclose = () => {
                if (unmounted) return;
                scheduleReconnectOrRedirect();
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
    }, [roomId, setRoomId, setChatMessages, navigate]);

    return (
        <div className="flex flex-col justify-between flex-1 min-w-0 h-full bg-gradient-to-b from-[#313338] via-[#202124] to-[#313338]">
            <div className="flex-1 min-h-0 overflow-y-auto">
                <ChatMessages chatMessages={chatMessages} />
            </div>
            <ChatInput messagesWebSocket={messagesWebSocket} />
        </div>
    );
}
