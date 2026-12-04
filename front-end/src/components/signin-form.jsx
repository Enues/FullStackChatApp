"use client";
import { useState } from "react";
import { User, ArrowLeft, Upload } from "lucide-react";
import { useNavigate, Link } from "react-router-dom";
import { apiUrl } from "@/lib/api";

/**
 * A glassmorphism-style registration form component.
 */
export function SignInForm() {
  const [name, setName] = useState("");
  const [imageFile, setImageFile] = useState(null);
  const [error, setError] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);

  const navigate = useNavigate();

  const applyChange = (event) => {
    setName(event.target.value);
    if (error) setError("");
  };

  const handleFileChange = (event) => {
    const file = event.target.files?.[0] ?? null;
    setImageFile(file);
    if (error) setError("");
  };

  const signin = async (e) => {
    e.preventDefault();
    const trimmedName = name.trim();
    if (!trimmedName) {
      setError("Please enter your name.");
      return;
    }
    if (!imageFile) {
      setError("Please select a profile image.");
      return;
    }

    setIsSubmitting(true);
    setError("");

    try {
      const formData = new FormData();
      formData.append("name", trimmedName);
      formData.append("image", imageFile);

      const res = await fetch(apiUrl("/api/v2/signin"), {
        method: "POST",
        credentials: "include",
        body: formData,
      });

      if (!res.ok) {
        if (res.status === 409) {
          setError("That username is already taken. Try logging in instead.");
        } else if (res.status === 400 || res.status === 412) {
          setError("Please provide a valid name and image (PNG, JPG, GIF, or WebP).");
        } else if (res.status === 503) {
          setError("Database is currently unavailable. Please try again later.");
        } else {
          setError("Sign up failed. Please try again.");
        }
        return;
      }

      const resp = await fetch(apiUrl("/api/v2/login"), {
        method: "POST",
        credentials: "include",
        headers: {
          "content-type": "application/json",
        },
        body: JSON.stringify({ name: trimmedName }),
      });

      if (resp.ok) {
        navigate("/chat");
        return;
      }

      setError("Account created, but automatic login failed. Please log in.");
    } catch {
      setError("Unable to reach the server. Please try again.");
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="w-full max-w-sm p-8 space-y-6 bg-white/10 backdrop-blur-lg rounded-2xl border border-white/20 shadow-2xl">
      <div className="text-center">
        <h2 className="text-3xl font-bold text-white">Create Account</h2>
        <p className="mt-2 text-sm text-gray-300">Sign up to continue</p>
      </div>
      <form method="POST" onSubmit={signin} className="space-y-5">
        <label className="flex items-center justify-center gap-2 w-full cursor-pointer rounded-xl border-2 border-dashed border-gray-400/60 hover:border-blue-400 p-3 text-sm text-white transition">
          <Upload size={16} />
          <span className="truncate">
            {imageFile ? imageFile.name : "Upload Profile Image"}
          </span>
          <input
            className="hidden"
            name="image"
            type="file"
            accept="image/png,image/jpeg,image/gif,image/webp"
            onChange={handleFileChange}
          />
        </label>

        <div className="relative z-0">
          <input
            name="name"
            type="text"
            id="floating_signin_name"
            value={name}
            className="block pb-5 pt-2.5 px-0 w-full text-sm text-white bg-transparent border-0 border-b-2 border-gray-300 appearance-none focus:outline-none focus:ring-0 focus:border-blue-500 peer"
            placeholder=" "
            onChange={applyChange}
            required
          />

          <label
            htmlFor="floating_signin_name"
            className="absolute text-sm text-gray-300 duration-300 transform -translate-y-6 scale-75 top-3 -z-10 origin-[0] peer-focus:left-0 peer-focus:text-blue-400 peer-placeholder-shown:scale-100 peer-placeholder-shown:translate-y-0 peer-focus:scale-75 peer-focus:-translate-y-6">
            <User className="inline-block mr-2 -mt-1" size={16} />
            Your Name
          </label>
        </div>

        {error && (
          <p className="text-sm text-red-300 bg-red-950/50 border border-red-400/40 rounded-lg px-3 py-2">
            {error}
          </p>
        )}

        <button
          type="submit"
          disabled={isSubmitting}
          className="group w-full flex items-center justify-center py-3 px-4 bg-blue-600 hover:bg-blue-700 disabled:opacity-60 disabled:cursor-not-allowed rounded-lg text-white font-semibold focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-900 focus:ring-blue-500 transition-all duration-300">
          {isSubmitting ? "Creating Account..." : "Sign Up"}
          <ArrowLeft className="ml-2 h-5 w-5 transform group-hover:translate-x-1 transition-transform" />
        </button>
      </form>
      <div className="flex items-center justify-between">
        <Link to="/" className="text-xs text-gray-300 hover:text-white transition">
          Already have an account? Log In
        </Link>
      </div>
    </div>
  );
}