import { RoomContext } from "@/context/roomContext";
import { useContext } from "react";

export function ChatMessageBox({ message, senderName, senderPfp, timestamp }) {
    const { name } = useContext(RoomContext);
    const avatarSrc = senderPfp ? `/uploads/${encodeURIComponent(senderPfp)}` : "/favicon.png";

    return (
        <div className={`flex ${senderName === name ? "flex-row-reverse" : "flex-row"} items-start m-4`}>
            <div className="h-12 w-12 shrink-0 border border-black rounded-full overflow-hidden">
                <img
                    src={avatarSrc}
                    alt={`${senderName} avatar`}
                    onError={(e) => {
                        e.currentTarget.onerror = null;
                        e.currentTarget.src = "/favicon.png";
                    }}
                    className="h-full w-full object-cover"
                />
            </div>
            <div className="flex flex-col px-4 max-w-[30rem] min-w-0">
                <section className="flex flex-row items-center gap-4 justify-between px-2 mb-1">
                    <span className="text-[16px] font-medium text-white truncate">{senderName}</span>
                    <span className="text-[12px] text-gray-300 shrink-0">{timestamp}</span>
                </section>
                <section className="rounded-2xl p-4 bg-gradient-to-r from-gray-700 via-gray-600 to-gray-700 text-white shadow-lg h-auto overflow-visible break-words whitespace-pre-wrap">
                    {message}
                </section>
            </div>
        </div>
    );
}
