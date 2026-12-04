import { useContext, useEffect, useState } from "react";
import { Navigate, Outlet } from "react-router-dom";
import { apiUrl } from "@/lib/api";
import { RoomContext } from "@/context/roomContext";

export default function Auth() {
    const [status, setStatus] = useState("checking");
    const { setName, setPfp } = useContext(RoomContext);

    useEffect(() => {
        let cancelled = false;

        async function checkAuthAndLoadUser() {
            try {
                const resp = await fetch(apiUrl("/api/v1/auth"), {
                    credentials: "include",
                });
                if (cancelled) return;

                if (resp.status !== 202) {
                    setStatus("no");
                    return;
                }

                // Hydrate user profile so direct loads or refreshes on /chat/room have name & pfp.
                const userResp = await fetch(apiUrl("/api/v1/user"), {
                    method: "GET",
                    credentials: "include",
                });
                if (cancelled) return;

                if (userResp.ok) {
                    const data = await userResp.json();
                    if (data.name != null) {
                        setName(data.name);
                    }
                    if (data.pfp != null) {
                        setPfp(data.pfp);
                    }
                }

                setStatus("yes");
            } catch {
                if (!cancelled) {
                    setStatus("no");
                }
            }
        }

        checkAuthAndLoadUser();

        return () => {
            cancelled = true;
        };
    }, [setName, setPfp]);

    if (status === "checking") {
        return (
            <div className="flex h-screen w-screen items-center justify-center bg-neutral-950 text-white">
                <p>Loading...</p>
            </div>
        );
    }

    if (status === "no") {
        return <Navigate to="/" replace />;
    }

    return <Outlet />;
}