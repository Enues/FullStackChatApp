


export function ChatMemberBox({ roomMember }) {
    const avatarSrc = roomMember.pfp
        ? `/uploads/${encodeURIComponent(roomMember.pfp)}`
        : "/favicon.png";

    return (
        <div className="mb-3 p-2 rounded-lg hover:bg-white/10 flex flex-row items-center gap-3 transition">
            <div className="w-10 h-10 shrink-0 rounded-full border border-black overflow-hidden">
                <img
                    src={avatarSrc}
                    alt={`${roomMember.name} avatar`}
                    onError={(e) => {
                        e.currentTarget.onerror = null;
                        e.currentTarget.src = "/favicon.png";
                    }}
                    className="w-full h-full object-cover"
                />
            </div>
            <span className="truncate text-sm font-medium">{roomMember.name}</span>
        </div>
    );
}
