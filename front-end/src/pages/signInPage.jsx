import { useNavigate } from 'react-router-dom'
import { SmokeyBackground} from '../components/login-form'
import { useEffect } from 'react'
import { SignInForm } from '@/components/signin-form'
import { apiUrl } from '@/lib/api'

export default function SignInPage(){

    const navigate = useNavigate()

    //once it completed do this
    useEffect(() => {
        let cancelled = false
        fetch(apiUrl("/api/v1/auth"), {
            credentials: "include"
        })
            .then(resp => {
                if (!cancelled && resp.status === 202) navigate("/chat", { replace: true })
            })
            .catch(() => {})
        return () => {
            cancelled = true
        }
    }, [navigate])


    return(

        <main className="relative w-screen h-screen bg-gray-900">
        <SmokeyBackground className="absolute inset-0" />
        <div className="relative z-10 flex items-center justify-center w-full h-full p-4">
            <SignInForm />
        </div>
        </main>
    )

}