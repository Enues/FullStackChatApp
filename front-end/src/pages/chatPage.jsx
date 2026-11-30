import { BackgroundPaths } from "@/components/background-paths"
import { RoomContext } from "@/context/roomContext"
import { useContext } from "react"
import { useEffect } from "react"
import { useState } from "react"
import { apiUrl } from "@/lib/api"

export default function ChatPage(){
    //get user data you must be logged in lol else idk man
    const [mode , setMode] = useState("dark")
    const {name , setName , pfp ,setPfp} = useContext(RoomContext)

    useEffect(() => {
        fetch(apiUrl("/api/v1/user") , {
            method: "GET",
            credentials: "include"
        })
        .then(resp => {
            if (!resp.ok) throw new Error("Failed to fetch user data");
            return resp.json();
        })
        .then(data => {
            if (data.name != null && data.name !== undefined){
                setName(data.name)
                setMode("dark")
            }
            if (data.pfp != null && data.pfp !== undefined){
               setPfp(data.pfp)
            }

        })
        .catch(err => console.error("ChatPage fetch error:", err))
    }, [setName, setPfp])

    //add switch mod to light or dark
    return (
        <div className={` ${mode}`}>
            <BackgroundPaths title={`Chat Now ${name}`}  />
        </div>
    )

}
