import { ArrowRight } from "lucide-react";

export default function SubmitButton({ disabled = false }) {
    return (
        <button
            type="submit"
            disabled={disabled}
            className="group w-full flex items-center justify-center py-3 px-4 bg-blue-600 hover:bg-blue-700 disabled:opacity-60 disabled:cursor-not-allowed rounded-lg text-white font-semibold focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-900 focus:ring-blue-500 transition-all duration-300"
        >
            {disabled ? "Logging In..." : "Log In"}
            <ArrowRight className="ml-2 h-5 w-5 transform group-hover:translate-x-1 transition-transform" />
        </button>
    );
}