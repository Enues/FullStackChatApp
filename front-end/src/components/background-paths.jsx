"use client";

import { motion } from "framer-motion";
import { Button } from "./button";
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useContext } from "react";
import { RoomContext } from "@/context/roomContext";
import { apiUrl } from "@/lib/api";

function FloatingPaths({
    position
}) {
    const paths = Array.from({ length: 36 }, (_, i) => ({
        id: i,
        d: `M-${380 - i * 5 * position} -${189 + i * 6}C-${
            380 - i * 5 * position
        } -${189 + i * 6} -${312 - i * 5 * position} ${216 - i * 6} ${
            152 - i * 5 * position
        } ${343 - i * 6}C${616 - i * 5 * position} ${470 - i * 6} ${
            684 - i * 5 * position
        } ${875 - i * 6} ${684 - i * 5 * position} ${875 - i * 6}`,
        color: `rgba(15,23,42,${0.1 + i * 0.03})`,
        width: 0.5 + i * 0.03,
        duration: 20 + (i * 0.277) % 10,
    }));

    return (
        <div className="absolute inset-0 pointer-events-none">
            <svg
                className="w-full h-full text-slate-950 dark:text-white"
                viewBox="0 0 696 316"
                fill="none">
                <title>Background Paths</title>
                {paths.map((path) => (
                    <motion.path
                        key={path.id}
                        d={path.d}
                        stroke="currentColor"
                        strokeWidth={path.width}
                        strokeOpacity={0.1 + path.id * 0.03}
                        initial={{ pathLength: 0.3, opacity: 0.6 }}
                        animate={{
                            pathLength: 1,
                            opacity: [0.3, 0.6, 0.3],
                            pathOffset: [0, 1, 0],
                        }}
                        transition={{
                            duration: path.duration,
                            repeat: Number.POSITIVE_INFINITY,
                            ease: "linear",
                        }} />
                ))}
            </svg>
        </div>
    );
}

export function BackgroundPaths( {title = "Background Paths"} ) {

    const words = title.split(" ");
    
    const navigate = useNavigate()
    const [showInput, setShowInput] = useState(false);
    const [roomInput, setRoomInput] = useState("");
    const [error, setError] = useState("");
    const { setRoomId } = useContext(RoomContext)

    const expand = () => {
        if(showInput){
            joinRoom()
            return
        }
        setError("");
        setShowInput(true);
    }
    
    const writeId = (event) =>{
        setRoomInput(event.target.value)
        if (error) setError("");
    }
    
    const createRoom = async () => {
        setError("");
        try {
            const resp = await fetch(apiUrl("/api/v1/room"),{
                credentials: "include",
            });
            if (resp.status === 401) {
                navigate("/", { replace: true });
                return;
            }
            if (!resp.ok) {
                setError("Failed to create a room. Please try again.");
                return;
            }
            const data = await resp.json();
            setRoomId(data.room_id)
            try {
                sessionStorage.setItem("room_id", data.room_id)
            } catch {
                // ignore storage errors
            }
            navigate("/chat/room")
        } catch (err) {
            console.error("createRoom error:", err);
            setError("Unable to reach the server.");
        }
    }

    const joinRoom = async () => {
        const trimmed = roomInput.trim();
        if (!trimmed) {
            setError("Please enter a room code.");
            return;
        }

        setError("");
        try {
            const checkUrl = new URL(apiUrl("/api/v1/room/exists"));
            checkUrl.searchParams.set("room_id", trimmed);
            const resp = await fetch(checkUrl, { credentials: "include" });
            if (resp.status === 401) {
                navigate("/", { replace: true });
                return;
            }
            if (!resp.ok) {
                setError("Room not found. Check the room code and try again.");
                return;
            }

            setRoomId(trimmed);
            try {
                sessionStorage.setItem("room_id", trimmed);
            } catch {
                // ignore storage errors
            }
            navigate("/chat/room");
        } catch {
            setError("Unable to reach the server.");
        }
    }


    return (
        <div
            className="relative min-h-screen w-full flex items-center justify-center overflow-hidden bg-white dark:bg-neutral-950">
            <div className="absolute inset-0">
                <FloatingPaths position={1} />
                <FloatingPaths position={-1} />
            </div>
            <div className="relative z-10 container mx-auto px-4 md:px-6 text-center">
                <motion.div
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    transition={{ duration: 2 }}
                    className="max-w-4xl mx-auto">
                    <h1
                        className="text-5xl sm:text-7xl md:text-8xl font-bold mb-8 ">
                        {words.map((word, wordIndex) => (
                            <span key={wordIndex} className="inline-block mr-4 last:mr-0">
                                {word.split("").map((letter, letterIndex) => (
                                    <motion.span
                                        key={`${wordIndex}-${letterIndex}`}
                                        initial={{ y: 100, opacity: 0 }}
                                        animate={{ y: 0, opacity: 1 }}
                                        transition={{
                                            delay:
                                                wordIndex * 0.1 +
                                                letterIndex * 0.03,
                                            type: "spring",
                                            stiffness: 150,
                                            damping: 25,
                                        }}
                                        className="inline-block text-transparent bg-clip-text 
                                        bg-gradient-to-r from-neutral-900 to-neutral-700/80 
                                        dark:from-white dark:to-white/80">
                                        {letter} 
                                    </motion.span>
                                ))}
                            </span>
                        ))}
                    </h1>
                    <div className="flex flex-col gap-4  justify-center items-center ">

                        <div
                        className="inline-block group relative bg-gradient-to-b from-black/10 to-white/10 
                        dark:from-white/10 dark:to-black/10 p-px rounded-2xl backdrop-blur-lg 
                        overflow-hidden shadow-lg hover:shadow-xl transition-shadow duration-300 max-w-[15rem]">
                        <Button
                            onClick={createRoom}
                            variant="ghost"
                            className="rounded-[1.15rem] px-8 py-6 text-lg font-semibold backdrop-blur-md 
                            bg-white/95 hover:bg-white/100 dark:bg-black/95 dark:hover:bg-black/100 
                            text-black dark:text-white transition-all duration-300 
                            group-hover:-translate-y-0.5 border border-black/10 dark:border-white/10
                            hover:shadow-md dark:hover:shadow-neutral-800/50">
                            <span className="opacity-90 group-hover:opacity-100 transition-opacity">
                                Create A Room
                            </span>
                            <span
                                className="ml-3 opacity-70 group-hover:opacity-100 group-hover:translate-x-1.5 
                             transition-all duration-300"> 
                             →
                            </span>
                        </Button>
                        </div>
                        <div
                            className="inline-block group relative bg-gradient-to-b from-black/10 to-white/10 
                            dark:from-white/10 dark:to-black/10 p-px rounded-2xl backdrop-blur-lg 
                            overflow-hidden shadow-lg hover:shadow-xl transition-shadow duration-300 max-w-[13rem]">
                                <Button
                                onClick={expand}
                                variant="ghost"
                                className="rounded-[1.15rem] px-8 py-6 text-lg font-semibold backdrop-blur-md 
                                bg-white/95 hover:bg-white/100 dark:bg-black/95 dark:hover:bg-black/100 
                                text-black dark:text-white transition-all duration-300 
                                group-hover:-translate-y-0.5 border border-black/10 dark:border-white/10
                                hover:shadow-md dark:hover:shadow-neutral-800/50">
                                <span className="opacity-90 group-hover:opacity-100 transition-opacity">
                                    Join A Room
                                </span>
                                <span
                                    className="ml-3 opacity-70 group-hover:opacity-100 group-hover:translate-x-1.5 
                                transition-all duration-300">
                                    →
                                </span>
                                </Button>
                        </div>
                        {showInput && (
                            <motion.input
                                initial={{ opacity: 0, scale: 0.95 }}
                                animate={{ opacity: 1, scale: 1 }}
                                exit={{ opacity: 0, scale: 0.95 }}
                                onChange={writeId}
                                onKeyDown={(e) => {
                                    if (e.key === "Enter") {
                                        e.preventDefault();
                                        joinRoom();
                                    }
                                }}
                                value={roomInput}
                                transition={{ duration: 0.2 }}
                                type="text"
                                placeholder="Enter room code"
                                className="px-6 py-3 bg-neutral-900 text-white rounded-lg border border-white/20 focus:outline-none focus:ring-2 focus:ring-cyan-200/50 placeholder-white/40"
                            />
                        )}
                        {error && (
                            <p className="text-sm text-red-400 bg-red-950/60 border border-red-400/40 rounded-lg px-4 py-2">
                                {error}
                            </p>
                        )}
                    </div>
                </motion.div>
            </div>
        </div>
    );
}
