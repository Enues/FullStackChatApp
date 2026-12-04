import { BackgroundPaths } from "@/components/background-paths"
import { RoomContext } from "@/context/roomContext"
import { useContext } from "react"
import { useEffect } from "react"
import { useState } from "react"
import { apiUrl } from "@/lib/api"

export default function ChatPage(){
    //get user data you must be logged in lol else idk man
    const [mode , setMode] = useState("dark")
    const {name , setName , setPfp} = useContext(RoomContext)

    useEffect(() => {
        let cancelled = false
        fetch(apiUrl("/api/v1/user") , {
            method: "GET",
            credentials: "include"
        })
        .then(resp => {
            if (!resp.ok) throw new Error("Failed to fetch user data");
            return resp.json();
        })
        .then(data => {
            if (cancelled) return;
            if (data.name != null){
                setName(data.name)
                setMode("dark")
            }
            if (data.pfp != null){
                setPfp(data.pfp)
            }
        })
        .catch(err => console.error("ChatPage fetch error:", err))

        return () => {
            cancelled = true
        }
    }, [setName, setPfp])

    //add switch mod to light or dark
    return (
        <div className={` ${mode}`}>
            <BackgroundPaths title={`Chat Now ${name}`}  />
        </div>
    )

}
