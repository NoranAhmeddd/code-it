import React, { useState, useMemo, useRef, useEffect, useCallback } from "react";
import { useParams, Link } from "@/app/router-compat";
import api, { getAuthToken } from "../services/api";
import {
  getCodeforcesRankColor,
  getRatingColor,
  getRankTitle,
  formatDate,
  formatRelativeTime,
  getVerdictColor,
  getVerdictLabel,
} from "../utils/helpers";
import { useApp } from "../context/AppContext";
import CodeViewerModal from "../components/CodeViewerModal";
import { COUNTRIES, CountryFlag, getCountryFlag } from "../data/countries";
import {
  LineChart,
  Line,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
  Cell,
} from "recharts";
import {
  Camera,
  UserPlus,
  UserCheck,
  Check,
  X,
  Trophy,
  Flame,
  Award,
  Settings,
  Star,
  FileCode,
  Calendar,
  Lock,
  Eye,
  CheckCircle,
  AlertCircle,
  Clock,
  ExternalLink,
  ChevronRight,
  Filter,
  Copy,
  TrendingUp,
  Globe,
  School,
  Mail,
  Users,
  Search,
  Upload,
  Sparkles,
  Shield,
  User as UserIcon,
} from "lucide-react";

function generateYearlyActivity(dailyActivity = []) {
  const activityByDate = new Map(dailyActivity.map((item) => [item.date, item]));
  const now = new Date();
  const today = new Date(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()));
  const dayCount = 52 * 7;

  return Array.from({ length: dayCount }, (_, index) => {
    const date = new Date(today);
    date.setUTCDate(today.getUTCDate() - (dayCount - index - 1));
    const dateStr = date.toISOString().slice(0, 10);
    const activity = activityByDate.get(dateStr);
    const count = activity?.count || 0;
    let level = 0;
    if (count >= 8) level = 4;
    else if (count >= 5) level = 3;
    else if (count >= 3) level = 2;
    else if (count > 0) level = 1;

    return {
      date: dateStr,
      count,
      acceptedCount: activity?.acceptedCount || 0,
      problemsSolved: activity?.problemsSolved || 0,
      level,
      dayOfWeek: date.getUTCDay(),
      dayName: date.toLocaleDateString("en-US", { weekday: "short", timeZone: "UTC" }),
      formattedDate: date.toLocaleDateString("en-US", {
        month: "short",
        day: "numeric",
        year: "numeric",
        timeZone: "UTC",
      }),
    };
  });
}

function getActivityStreaks(dailyActivity = []) {
  const activeDates = new Set(
    dailyActivity
      .filter((item) => item.count > 0 || item.acceptedCount > 0 || item.problemsSolved > 0)
      .map((item) => item.date),
  );
  const sortedDates = [...activeDates].sort();
  let maxStreak = 0;
  let run = 0;
  let previousDate = null;

  for (const dateString of sortedDates) {
    const date = new Date(`${dateString}T00:00:00Z`);
    if (previousDate && date.getTime() - previousDate.getTime() === 86400000) {
      run += 1;
    } else {
      run = 1;
    }
    maxStreak = Math.max(maxStreak, run);
    previousDate = date;
  }

  const now = new Date();
  const today = new Date(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()));
  let cursor = today;
  if (!activeDates.has(today.toISOString().slice(0, 10))) {
    cursor.setUTCDate(cursor.getUTCDate() - 1);
    if (!activeDates.has(cursor.toISOString().slice(0, 10))) {
      return { currentStreak: 0, maxStreak };
    }
  }

  let currentStreak = 0;
  while (activeDates.has(cursor.toISOString().slice(0, 10))) {
    currentStreak += 1;
    cursor.setUTCDate(cursor.getUTCDate() - 1);
  }

  return { currentStreak, maxStreak };
}

function getDistributionColor(rating) {
  if (rating < 1200) return "#9ca3af";
  if (rating < 1400) return "#4ade80";
  if (rating < 1600) return "#2dd4bf";
  if (rating < 1900) return "#60a5fa";
  if (rating < 2200) return "#c084fc";
  if (rating < 2400) return "#fbbf24";
  if (rating < 2600) return "#fb923c";
  return "#f43f5e";
}

// Custom High-Contrast Tooltip for Rating Distribution
function CustomDistributionTooltip({ active, payload }) {
  if (active && payload && payload.length) {
    const data = payload[0].payload;
    return (
      <div className="bg-slate-900 border-2 border-slate-700 p-3 rounded-xl shadow-2xl backdrop-blur-md min-w-[170px] space-y-1.5 z-50">
        <div className="flex items-center justify-between text-xs font-mono border-b border-slate-800 pb-1.5">
          <span className="text-slate-400">Rating Tier:</span>
          <span
            className="font-bold px-2 py-0.5 rounded text-xs"
            style={{ backgroundColor: `${data.color}20`, color: data.color }}
          >
            {data.rating}
          </span>
        </div>
        <div>
          <div className="text-[11px] text-slate-400 font-medium">Problems Solved</div>
          <div className="text-2xl font-black font-mono text-emerald-400 mt-0.5 drop-shadow-sm">
            {data.count.toLocaleString()}
          </div>
        </div>
      </div>
    );
  }
  return null;
}

export default function UserProfilePage() {
  const { username } = useParams();
  // Using key={username || 'me'} forces React to cleanly unmount and remount a fresh
  // instance when navigating between profiles. This prevents stale state or profile flash.
  return <UserProfileContent key={username || "me"} username={username} />;
}

function UserProfileContent({ username }) {
  const {
    currentUser,
    isAuthenticated,
    authToken,
    updateProfile,
    setCurrentUserFriends,
    toggleFriend,
    changePassword,
  } = useApp();
  const activeToken = authToken || getAuthToken();

  const [profileData, setProfileData] = useState(null);
  const [profileLoading, setProfileLoading] = useState(true);
  const [profileError, setProfileError] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    setProfileLoading(true);
    setProfileError("");
    setProfileData(null);

    api
      .getProfile(username, { signal: controller.signal })
      .then((profile) => {
        if (!profile) throw new Error("Profile data was not returned by the API.");
        setProfileData(profile);
      })
      .catch((error) => {
        if (error.name !== "AbortError") {
          setProfileError(error.message || "Failed to load this profile.");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setProfileLoading(false);
      });

    return () => controller.abort();
  }, [username]);

  const targetUser = useMemo(() => {
    if (profileData?.user) return profileData.user;
    return {
      id: `u-${username}`,
      username: username || "",
      displayName: username || "",
      email: "",
      rating: 0,
      maxRating: 0,
      rank: "Unranked",
      globalRank: 0,
      country: "",
      flag: "",
      avatar: null,
      university: "",
      bio: "",
      problemsSolved: 0,
      contestsParticipated: 0,
      joinedDate: "",
      friends: [],
      followers: [],
      contribution: 0,
      hideFriendsAdded: false,
      hideWhoAddedMe: false,
    };
  }, [profileData, username]);

  const isSelf = currentUser && currentUser.username === targetUser.username;
  const user = targetUser;

  // Active section tab: starts cleanly on 'main' for every profile
  const [activeTab, setActiveTab] = useState("main");

  // Ensure private tab (Settings & Security) is never active on other users' profiles
  useEffect(() => {
    if (!isSelf && activeTab === "settings") {
      setActiveTab("main");
    }
  }, [isSelf, activeTab]);

  // Heatmap tooltip state
  const [hoveredDay, setHoveredDay] = useState(null);

  // File input refs for uploading photos from computer
  const fileInputRef = useRef(null);
  const settingsFileInputRef = useRef(null);

  const resolveCountryName = (rawCountry) => {
    if (!rawCountry) return "";
    const trimmed = String(rawCountry).trim();
    const byCode = COUNTRIES.find((c) => c.code.toLowerCase() === trimmed.toLowerCase());
    if (byCode) return byCode.name;
    const byName = COUNTRIES.find((c) => c.name.toLowerCase() === trimmed.toLowerCase());
    return byName ? byName.name : trimmed;
  };

  const resolveCountryCode = (rawCountry) => {
    if (!rawCountry) return "";
    const trimmed = String(rawCountry).trim();
    const byName = COUNTRIES.find((c) => c.name.toLowerCase() === trimmed.toLowerCase());
    if (byName) return byName.code.toUpperCase();
    if (/^[A-Za-z]{2,5}$/.test(trimmed)) return trimmed.toUpperCase();
    return "";
  };

  // Settings form state
  const [settingsHandle, setSettingsHandle] = useState(user.username || "");
  const [settingsName, setSettingsName] = useState(user.displayName || "");
  const [settingsEmail, setSettingsEmail] = useState(user.email || "");
  const [settingsCountry, setSettingsCountry] = useState(resolveCountryName(user.country));
  const [settingsFlag, setSettingsFlag] = useState(user.flag || "");
  const [settingsUniversity, setSettingsUniversity] = useState(user.university || "");
  const [settingsBio, setSettingsBio] = useState(user.bio || "");
  const [settingsAvatar, setSettingsAvatar] = useState(user.avatar || "");
  const [savingProfile, setSavingProfile] = useState(false);
  const [profileSaveError, setProfileSaveError] = useState("");

  useEffect(() => {
    setSettingsHandle(user.username || "");
    setSettingsName(user.displayName || "");
    setSettingsEmail(user.email || "");
    setSettingsCountry(resolveCountryName(user.country));
    setSettingsFlag(user.flag || "");
    setSettingsUniversity(user.university || "");
    setSettingsBio(user.bio || "");
    setSettingsAvatar(user.avatar || "");
  }, [user]);

  // Friends search, requests, and action state
  const [friendSearch, setFriendSearch] = useState("");
  const [newFriendHandle, setNewFriendHandle] = useState("");
  const [friendActionState, setFriendActionState] = useState({ type: "", text: "" });
  const [friendActionBusy, setFriendActionBusy] = useState("");
  const [apiFriends, setApiFriends] = useState(null);
  const [friendRequests, setFriendRequests] = useState({ incoming: [], outgoing: [] });
  const [friendRequestsError, setFriendRequestsError] = useState("");
  const friendMsgTimerRef = useRef(null);

  const showFriendMessage = useCallback((type, text, autoClearMs = 4000) => {
    if (friendMsgTimerRef.current) {
      clearTimeout(friendMsgTimerRef.current);
      friendMsgTimerRef.current = null;
    }
    setFriendActionState({ type, text });
    if (autoClearMs > 0 && type === "success") {
      friendMsgTimerRef.current = setTimeout(() => {
        setFriendActionState({ type: "", text: "" });
        friendMsgTimerRef.current = null;
      }, autoClearMs);
    }
  }, []);

  useEffect(() => {
    return () => {
      if (friendMsgTimerRef.current) {
        clearTimeout(friendMsgTimerRef.current);
      }
    };
  }, []);

  const refreshFriendsAndRequests = useCallback(
    async (signal) => {
      if (!targetUser?.username) return;
      try {
        const friendsResp =
          isSelf && isAuthenticated && activeToken
            ? await api.getFriends({ token: activeToken, signal })
            : await api.getUserFriends(targetUser.username, { signal });
        if (signal?.aborted) return;
        const rows = Array.isArray(friendsResp?.friends) ? friendsResp.friends : [];
        setApiFriends(
          rows.map((f) => ({
            id: String(f.user_id ?? f.username),
            username: f.username,
            displayName: f.display_name || f.username,
            avatar: f.avatar_url || null,
            rating: f.rating ?? 0,
            rank: f.rank_title || "Unrated",
            since: f.since || "",
          })),
        );
        if (isSelf && isAuthenticated && activeToken) {
          setCurrentUserFriends(rows.map((f) => f.username).filter(Boolean));
        }
      } catch (err) {
        if (err?.name !== "AbortError" && !signal?.aborted) {
          setApiFriends(null);
        }
      }

      if (isAuthenticated && activeToken) {
        try {
          const reqs = await api.getFriendRequests({ token: activeToken, signal });
          if (signal?.aborted) return;
          setFriendRequestsError("");
          setFriendRequests({
            incoming: Array.isArray(reqs?.incoming) ? reqs.incoming : [],
            outgoing: Array.isArray(reqs?.outgoing) ? reqs.outgoing : [],
          });
        } catch (err) {
          if (err?.name !== "AbortError" && !signal?.aborted) {
            setFriendRequestsError(err?.message || "Could not load friend requests.");
          }
        }
      } else {
        setFriendRequests({ incoming: [], outgoing: [] });
        setFriendRequestsError("");
      }
    },
    [targetUser?.username, isSelf, isAuthenticated, activeToken, setCurrentUserFriends],
  );

  useEffect(() => {
    if (profileLoading || profileError || !profileData?.user?.username) return;
    const controller = new AbortController();
    refreshFriendsAndRequests(controller.signal);
    return () => controller.abort();
  }, [profileLoading, profileError, profileData?.user?.username, refreshFriendsAndRequests]);

  // Password fields
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [passwordMsg, setPasswordMsg] = useState({ type: "", text: "" });
  const [profileSuccessMsg, setProfileSuccessMsg] = useState("");

  // Submissions filters and modal
  const [verdictFilter, setVerdictFilter] = useState("ALL");
  const [selectedSubmissionCode, setSelectedSubmissionCode] = useState(null);

  const userLower = String(user.username || "").toLowerCase();
  const myFriendsLower = useMemo(() => {
    const names = [
      ...(currentUser?.friends || []),
      ...(currentUser?.followers || []),
      ...(isSelf && Array.isArray(apiFriends) ? apiFriends.map((f) => f.username) : []),
    ];
    return new Set(names.map((n) => String(n || "").toLowerCase()).filter(Boolean));
  }, [currentUser?.friends, currentUser?.followers, isSelf, apiFriends]);

  const isFriend = Boolean(userLower) && myFriendsLower.has(userLower);
  const outgoingPending = useMemo(
    () =>
      friendRequests.outgoing.find(
        (r) => String(r.receiver_username || "").toLowerCase() === userLower,
      ) || null,
    [friendRequests.outgoing, userLower],
  );
  const incomingPending = useMemo(
    () =>
      friendRequests.incoming.find(
        (r) => String(r.requester_username || "").toLowerCase() === userLower,
      ) || null,
    [friendRequests.incoming, userLower],
  );

  // Handle direct file upload from PC
  const handleImageFileUpload = (e) => {
    const file = e.target.files?.[0];
    if (!file) return;

    if (!file.type.startsWith("image/")) {
      alert("Please select an image file (PNG, JPG, WebP, etc.).");
      return;
    }

    const reader = new FileReader();
    reader.onload = async (event) => {
      const dataUrl = event.target.result;
      setSettingsAvatar(dataUrl);
      if (isSelf) {
        try {
          setProfileSaveError("");
          const updated = await updateProfile({ avatar: dataUrl });
          if (updated) {
            setProfileData(updated);
          }
          setProfileSuccessMsg("Profile photo updated successfully!");
          setTimeout(() => setProfileSuccessMsg(""), 4000);
        } catch (err) {
          setProfileSaveError(err.message || "Failed to update profile photo.");
        }
      }
    };
    reader.readAsDataURL(file);
  };

  // Submissions for this user
  const userSubmissions = useMemo(() => {
    return profileData?.submissions || [];
  }, [profileData]);

  const filteredSubmissions = useMemo(() => {
    if (verdictFilter === "ALL") return userSubmissions;
    return userSubmissions.filter((s) => s.verdict === verdictFilter);
  }, [userSubmissions, verdictFilter]);

  // Heatmap dataset
  const dailyActivity = profileData?.dailyActivity || [];
  const heatmapDays = useMemo(() => generateYearlyActivity(dailyActivity), [dailyActivity]);
  const activityStreaks = useMemo(() => getActivityStreaks(dailyActivity), [dailyActivity]);
  const activitySubmissionCount = heatmapDays.reduce((sum, day) => sum + day.count, 0);

  // Accepted friends list from the backend (falls back to profile handles without fabricated stats)
  const friendsList = useMemo(() => {
    if (Array.isArray(apiFriends)) {
      return apiFriends;
    }
    const merged = Array.from(
      new Set([...(targetUser?.friends || []), ...(targetUser?.followers || [])]),
    );
    return merged.map((h) => ({
      id: `u-${h}`,
      username: h,
      displayName: h,
      rating: 0,
      rank: "Unrated",
      avatar: null,
      since: "",
    }));
  }, [apiFriends, targetUser?.friends, targetUser?.followers]);

  const filteredFriends = useMemo(() => {
    if (!friendSearch.trim()) return friendsList;
    const q = friendSearch.toLowerCase();
    return friendsList.filter(
      (f) =>
        f.username.toLowerCase().includes(q) ||
        f.displayName?.toLowerCase().includes(q),
    );
  }, [friendsList, friendSearch]);

  if (profileLoading) {
    return <div className="max-w-6xl mx-auto px-4 py-8 text-slate-300">Loading profile…</div>;
  }

  if (profileError) {
    return (
      <div role="alert" className="max-w-6xl mx-auto px-4 py-8 text-rose-300">
        Could not load this profile: {profileError}
      </div>
    );
  }

  const handleAddFriendSubmit = async (e) => {
    e.preventDefault();
    const handle = newFriendHandle.trim();
    if (!handle || friendActionBusy) return;
    setFriendActionBusy("add");
    setFriendActionState({ type: "", text: "" });
    try {
      const res = await toggleFriend(handle);
      if (res?.status === "removed") {
        showFriendMessage("success", `Removed @${handle} from your friends.`);
      } else {
        const canonical = res?.request?.receiver_username || handle;
        showFriendMessage("success", `Friend request sent to @${canonical}.`);
      }
      setNewFriendHandle("");
      await refreshFriendsAndRequests();
    } catch (err) {
      showFriendMessage("error", err?.message || `Could not send friend request to @${handle}.`, 0);
    } finally {
      setFriendActionBusy("");
    }
  };

  const handleAcceptRequest = async (requesterUsername) => {
    if (!isAuthenticated || !activeToken) {
      showFriendMessage("error", "Please sign in to accept friend requests.", 0);
      return;
    }
    setFriendActionBusy(`accept:${requesterUsername}`);
    setFriendActionState({ type: "", text: "" });
    try {
      await api.acceptFriendRequest(requesterUsername, { token: activeToken });
      showFriendMessage("success", `You are now friends with @${requesterUsername}.`);
      await refreshFriendsAndRequests();
    } catch (err) {
      showFriendMessage("error", err?.message || "Failed to accept friend request.", 0);
    } finally {
      setFriendActionBusy("");
    }
  };

  const handleRejectRequest = async (requesterUsername) => {
    if (!isAuthenticated || !activeToken) {
      showFriendMessage("error", "Please sign in to reject friend requests.", 0);
      return;
    }
    setFriendActionBusy(`reject:${requesterUsername}`);
    setFriendActionState({ type: "", text: "" });
    try {
      await api.rejectFriendRequest(requesterUsername, { token: activeToken });
      showFriendMessage("success", `Declined friend request from @${requesterUsername}.`);
      await refreshFriendsAndRequests();
    } catch (err) {
      showFriendMessage("error", err?.message || "Failed to reject friend request.", 0);
    } finally {
      setFriendActionBusy("");
    }
  };

  const handleCancelRequest = async (targetUsername) => {
    if (!isAuthenticated || !activeToken) {
      showFriendMessage("error", "Please sign in to cancel friend requests.", 0);
      return;
    }
    setFriendActionBusy(`cancel:${targetUsername}`);
    setFriendActionState({ type: "", text: "" });
    try {
      await api.cancelFriendRequest(targetUsername, { token: activeToken });
      showFriendMessage("success", `Cancelled friend request to @${targetUsername}.`);
      await refreshFriendsAndRequests();
    } catch (err) {
      showFriendMessage("error", err?.message || "Failed to cancel friend request.", 0);
    } finally {
      setFriendActionBusy("");
    }
  };

  const handleRemoveFriend = async (friendUsername) => {
    if (!isAuthenticated || !activeToken) {
      showFriendMessage("error", "Please sign in to remove friends.", 0);
      return;
    }
    setFriendActionBusy(`remove:${friendUsername}`);
    setFriendActionState({ type: "", text: "" });
    try {
      await api.removeFriend(friendUsername, { token: activeToken });
      showFriendMessage("success", `Removed @${friendUsername} from your friends.`);
      await refreshFriendsAndRequests();
    } catch (err) {
      showFriendMessage("error", err?.message || "Failed to remove friend.", 0);
    } finally {
      setFriendActionBusy("");
    }
  };

  const handleHeaderFriendAction = async () => {
    if (friendActionBusy) return;
    if (!isAuthenticated || !activeToken) {
      showFriendMessage("error", "Please sign in to send friend requests.", 0);
      return;
    }
    if (isFriend) {
      await handleRemoveFriend(user.username);
      return;
    }
    if (outgoingPending) {
      await handleCancelRequest(outgoingPending.receiver_username || user.username);
      return;
    }
    setFriendActionBusy("header");
    setFriendActionState({ type: "", text: "" });
    try {
      const res = await toggleFriend(user.username);
      const canonical = res?.request?.receiver_username || user.username;
      showFriendMessage("success", `Friend request sent to @${canonical}.`);
      await refreshFriendsAndRequests();
    } catch (err) {
      showFriendMessage("error", err?.message || "Failed to send friend request.", 0);
    } finally {
      setFriendActionBusy("");
    }
  };

  // Handle Profile Update
  const handleSaveSettings = async (e) => {
    e.preventDefault();
    setSavingProfile(true);
    setProfileSaveError("");
    setProfileSuccessMsg("");
    try {
      const payload = {
        username: settingsHandle,
        displayName: settingsName,
        email: settingsEmail,
        countryCode: resolveCountryCode(settingsCountry),
        university: settingsUniversity,
        bio: settingsBio,
        avatar: settingsAvatar || "",
      };
      const updated = await updateProfile(payload);
      if (updated) {
        setProfileData(updated);
      }
      setProfileSuccessMsg("Profile details successfully saved to database!");
      setTimeout(() => setProfileSuccessMsg(""), 4000);
    } catch (err) {
      setProfileSaveError(err.message || "Failed to save profile details.");
    } finally {
      setSavingProfile(false);
    }
  };

  // Handle Password Update
  const handlePasswordChange = async (e) => {
    e.preventDefault();
    setPasswordMsg({ type: "", text: "" });
    if (!currentPassword) {
      setPasswordMsg({ type: "error", text: "Please enter your current password." });
      return;
    }
    if (newPassword.length < 6) {
      setPasswordMsg({ type: "error", text: "New password must be at least 6 characters." });
      return;
    }
    if (newPassword !== confirmPassword) {
      setPasswordMsg({ type: "error", text: "Passwords do not match." });
      return;
    }

    try {
      await changePassword(currentPassword, newPassword);
      setPasswordMsg({ type: "success", text: "Password has been updated successfully!" });
      setCurrentPassword("");
      setNewPassword("");
      setConfirmPassword("");
      setTimeout(() => setPasswordMsg({ type: "", text: "" }), 4000);
    } catch (err) {
      setPasswordMsg({ type: "error", text: err.message || "Failed to update password." });
    }
  };

  const ratingHistory = profileData?.ratingHistory || [];
  const pastContests = profileData?.pastContests || [];
  const solvedRatingDistribution = (profileData?.solvedRatingDistribution || []).map((item) => ({
    ...item,
    rating: String(item.rating),
    color: getDistributionColor(item.rating),
  }));

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6 lg:py-8 space-y-6">
      {/* Hidden file input for open file popup */}
      <input
        type="file"
        ref={fileInputRef}
        accept="image/*"
        onChange={handleImageFileUpload}
        className="hidden"
      />

      {/* Profile Header Navigation Tabs */}
      <div className="flex flex-wrap items-center justify-between border-b border-slate-800/80 pb-2 gap-4">
        <div className="flex flex-wrap items-center gap-1 sm:gap-1.5 text-xs font-medium">
          {[
            { id: "main", label: "Main Profile", icon: UserIcon },
            {
              id: "friends",
              label:
                isSelf && friendRequests.incoming.length > 0
                  ? `Friends (${friendsList.length}) • ${friendRequests.incoming.length} req`
                  : `Friends with Me (${friendsList.length})`,
              icon: Users,
            },
            { id: "submissions", label: `Submissions (${userSubmissions.length})`, icon: FileCode },
            { id: "contests", label: `Past Contests (${pastContests.length})`, icon: Trophy },
            ...(isSelf ? [{ id: "settings", label: "Settings & Security", icon: Settings }] : []),
          ].map((tab) => {
            const Icon = tab.icon;
            const isActive = activeTab === tab.id;
            return (
              <button
                type="button"
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`cursor-pointer flex items-center space-x-1.5 px-3 sm:px-3.5 py-2 rounded-lg transition border font-mono text-xs whitespace-nowrap arena-tabular ${
                  isActive
                    ? "border-blue-500/40 text-blue-300 bg-blue-500/15 font-semibold"
                    : "border-transparent text-slate-400 hover:text-slate-100 hover:bg-white/[0.05]"
                }`}
              >
                <Icon size={14} />
                <span>{tab.label}</span>
              </button>
            );
          })}
        </div>

        <div className="text-xs font-mono text-slate-400 hidden sm:flex items-center space-x-2">
          <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
          <span>Online</span>
        </div>
      </div>

      {/* ========================================================
          TAB 1: MAIN PROFILE (Spacious & Clean, Each Item on Its Own Line)
          ======================================================== */}
      {activeTab === "main" && (
        <div className="space-y-6">
          {/* Main User Profile Card */}
          <div className="cp-card p-6 md:p-8">
            <div className="flex flex-col md:flex-row items-start justify-between gap-6 border-b border-slate-800 pb-6">
              {/* Left Column: Avatar & Identification */}
              <div className="flex items-start space-x-5">
                <div className="relative group shrink-0">
                  <div className="w-28 h-28 rounded-2xl bg-slate-900 border-2 border-slate-700 overflow-hidden flex items-center justify-center font-bold text-slate-300 text-3xl shadow-xl">
                    {user.avatar ? (
                      <img
                        src={user.avatar}
                        alt={user.username}
                        className="w-full h-full object-cover"
                      />
                    ) : (
                      <span>{user.username?.slice(0, 1).toUpperCase()}</span>
                    )}
                  </div>
                  {isSelf && (
                    <button
                      onClick={() => fileInputRef.current?.click()}
                      className="absolute inset-0 bg-black/60 text-white rounded-2xl opacity-0 group-hover:opacity-100 transition flex flex-col items-center justify-center text-[10px] font-semibold"
                      title="Upload photo from computer"
                    >
                      <Upload size={18} className="mb-0.5" />
                      <span>Open File</span>
                    </button>
                  )}
                </div>

                <div className="space-y-2">
                  <div
                    className={`text-xs uppercase font-mono tracking-wider font-bold ${getCodeforcesRankColor(user.rating)}`}
                  >
                    {user.rank || "Unranked"}
                  </div>

                  <div className="flex items-center space-x-3">
                    <h1
                      className={`arena-display text-2xl sm:text-3xl font-bold ${getRatingColor(user.rating)}`}
                    >
                      {user.username}
                    </h1>

                    {!isSelf && (
                      <div className="flex flex-wrap items-center gap-2">
                        {incomingPending ? (
                          <>
                            <button
                              type="button"
                              disabled={Boolean(friendActionBusy)}
                              onClick={() => handleAcceptRequest(incomingPending.requester_username)}
                              className="inline-flex items-center space-x-1.5 px-3 py-1 rounded-md text-xs font-semibold transition bg-emerald-600 hover:bg-emerald-500 text-white disabled:opacity-60"
                            >
                              <Check size={13} />
                              <span>Accept Request</span>
                            </button>
                            <button
                              type="button"
                              disabled={Boolean(friendActionBusy)}
                              onClick={() => handleRejectRequest(incomingPending.requester_username)}
                              className="inline-flex items-center space-x-1.5 px-3 py-1 rounded-md text-xs font-semibold transition bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 disabled:opacity-60"
                            >
                              <X size={13} />
                              <span>Reject</span>
                            </button>
                          </>
                        ) : (
                          <button
                            type="button"
                            disabled={Boolean(friendActionBusy)}
                            onClick={handleHeaderFriendAction}
                            className={`inline-flex items-center space-x-1.5 px-3 py-1 rounded-md text-xs font-semibold transition disabled:opacity-60 ${
                              isFriend
                                ? "bg-emerald-950/40 text-emerald-400 border border-emerald-500/30 hover:bg-rose-950/40 hover:text-rose-300 hover:border-rose-500/30"
                                : outgoingPending
                                  ? "bg-amber-950/40 text-amber-300 border border-amber-500/30 hover:bg-slate-800"
                                  : "bg-blue-600 hover:bg-blue-500 text-white"
                            }`}
                          >
                            {isFriend ? (
                              <>
                                <UserCheck size={13} />
                                <span>Friends ✓</span>
                              </>
                            ) : outgoingPending ? (
                              <>
                                <Clock size={13} />
                                <span>Request Sent</span>
                              </>
                            ) : (
                              <>
                                <UserPlus size={13} />
                                <span>{friendActionBusy === "header" ? "Sending..." : "Add Friend"}</span>
                              </>
                            )}
                          </button>
                        )}
                      </div>
                    )}
                  </div>

                  {!isSelf && friendActionState.text && (
                    <div
                      role={friendActionState.type === "error" ? "alert" : "status"}
                      className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md text-[11px] font-medium ${
                        friendActionState.type === "error"
                          ? "bg-rose-950/50 text-rose-300 border border-rose-500/30"
                          : "bg-emerald-950/50 text-emerald-300 border border-emerald-500/30"
                      }`}
                    >
                      {friendActionState.type === "error" ? (
                        <AlertCircle size={12} />
                      ) : (
                        <CheckCircle size={12} />
                      )}
                      <span>{friendActionState.text}</span>
                    </div>
                  )}

                  <div className="text-xs text-slate-300">
                    <span className="font-semibold text-white">{user.displayName}</span>
                    <span className="text-slate-500 mx-1.5">•</span>
                    <span className="inline-flex items-center gap-1.5 align-middle">
                      <CountryFlag country={user.country} className="w-5 h-3.5" />
                      <span>{user.country}</span>
                    </span>
                    {user.university && (
                      <>
                        <span className="text-slate-500 mx-1.5">•</span>
                        <span>{user.university}</span>
                      </>
                    )}
                  </div>

                  {/* SPATIOUS LINES: Bio, Registration, Last Seen, Contribution, Friends - each on own line */}
                  <div className="pt-3 space-y-2.5">
                    {/* Line 1: Bio */}
                    {user.bio && (
                      <div className="py-1">
                        <p className="text-xs text-slate-300 italic bg-slate-900/80 border-l-2 border-blue-500 pl-3 py-2 rounded-r max-w-xl leading-relaxed">
                          "{user.bio}"
                        </p>
                      </div>
                    )}

                    {/* Line 2: Registration */}
                    <div className="flex items-center space-x-2.5 text-xs text-slate-300 font-mono">
                      <Calendar size={14} className="text-blue-400 shrink-0" />
                      <span>
                        Registered:{" "}
                        <strong className="text-white font-bold">
                          {user.joinedDate ? formatDate(user.joinedDate) : "—"}
                        </strong>{" "}
                      </span>
                    </div>

                    {/* Line 3: Last Seen / Status */}
                    <div className="flex items-center space-x-2.5 text-xs text-slate-300 font-mono">
                      <Clock size={14} className="text-emerald-400 shrink-0" />
                      <span>
                        Last visit:{" "}
                        <strong className="text-white font-bold">
                          {user.lastLogin ? formatRelativeTime(user.lastLogin) : "Unknown"}
                        </strong>
                      </span>
                    </div>

                    {/* Line 4: Contribution */}
                    <div className="flex items-center space-x-2.5 text-xs text-slate-300 font-mono">
                      <Sparkles size={14} className="text-amber-400 shrink-0" />
                      <span>
                        Contribution:{" "}
                        <strong className="text-emerald-400 font-bold">
                          +{user.contribution ?? 0}
                        </strong>
                      </span>
                    </div>

                    {/* Line 5: Unified Friends with Me Link */}
                    <div className="flex items-center space-x-2.5 text-xs text-slate-300 font-mono pt-0.5">
                      <Users size={14} className="text-purple-400 shrink-0" />
                      <span>
                        Friends with Me:{" "}
                        <strong className="text-blue-400 font-bold">
                          {friendsList.length}
                        </strong>
                      </span>
                      <span className="text-slate-600">•</span>
                      <button
                        type="button"
                        onClick={() => setActiveTab("friends")}
                        className="text-blue-400 hover:text-blue-300 hover:underline font-bold flex items-center space-x-1"
                      >
                        <span>View Friends</span>
                        <ChevronRight size={13} />
                      </button>
                    </div>
                  </div>
                </div>
              </div>

              {/* Right Column: Contest Rating Box */}
              <div className="bg-slate-950/70 border border-slate-800 rounded-xl p-4 sm:p-5 text-left md:text-right shrink-0 min-w-[200px]">
                <div className="text-[11px] text-slate-400 uppercase tracking-widest font-mono">
                  Contest Rating
                </div>
                <div
                  className={`text-4xl font-black font-mono mt-1 ${getRatingColor(user.rating)}`}
                >
                  {user.rating}
                </div>
                <div className="text-xs text-slate-400 mt-1">
                  max.{" "}
                  <strong className={getCodeforcesRankColor(user.maxRating)}>
                    {getRankTitle(user.maxRating)}
                  </strong>
                  , <strong className="text-slate-200">{user.maxRating ?? 0}</strong>
                </div>
                <div className="text-[11px] text-slate-500 mt-1">
                  Global Rank:{" "}
                  <strong className="text-white">
                    {user.globalRank > 0 ? `#${user.globalRank}` : "—"}
                  </strong>
                </div>
              </div>
            </div>

            {/* Quick Stats Grid */}
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-4 pt-6 text-center">
              <div className="bg-slate-900/60 border border-slate-800/80 rounded-lg p-3">
                <div className="text-[11px] text-slate-400 uppercase font-mono">
                  Problems Solved
                </div>
                <div className="text-xl font-bold font-mono text-emerald-400 mt-0.5">
                  {user.problemsSolved?.toLocaleString() ?? "0"}
                </div>
              </div>
              <div className="bg-slate-900/60 border border-slate-800/80 rounded-lg p-3">
                <div className="text-[11px] text-slate-400 uppercase font-mono">
                  Contests Played
                </div>
                <div className="text-xl font-bold font-mono text-blue-400 mt-0.5">
                  {user.contestsParticipated ?? 0}
                </div>
              </div>
              <div className="bg-slate-900/60 border border-slate-800/80 rounded-lg p-3">
                <div className="text-[11px] text-slate-400 uppercase font-mono">Current Streak</div>
                <div className="text-xl font-bold font-mono text-amber-400 mt-0.5 flex items-center justify-center space-x-1">
                  <Flame size={18} />
                  <span>{activityStreaks.currentStreak} days</span>
                </div>
              </div>
              <div className="bg-slate-900/60 border border-slate-800/80 rounded-lg p-3">
                <div className="text-[11px] text-slate-400 uppercase font-mono">
                  Total Submissions
                </div>
                <div className="text-xl font-bold font-mono text-purple-400 mt-0.5">
                  {userSubmissions.length.toLocaleString()}
                </div>
              </div>
            </div>
          </div>

          {/* ========================================================
              CODEFORCES / GITHUB SUBMISSION ACTIVITY HEATMAP
              ======================================================== */}
          <div className="cp-card p-6 space-y-4">
            <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-2 border-b border-slate-800 pb-3">
              <div>
                <h2 className="text-sm font-bold text-white uppercase tracking-wider font-mono flex items-center space-x-2">
                  <Calendar size={15} className="text-blue-400" />
                  <span>Annual Submission Heatmap</span>
                </h2>
                <div className="text-xs text-slate-400 mt-0.5">
                  {activitySubmissionCount.toLocaleString()} submissions in the last 364 days
                </div>
              </div>

              <div className="text-xs font-mono text-slate-400 flex items-center space-x-3">
                <span>
                  Streak:{" "}
                  <strong className="text-amber-400">{activityStreaks.currentStreak} days</strong>
                </span>
                <span>•</span>
                <span>
                  Max Streak:{" "}
                  <strong className="text-emerald-400">{activityStreaks.maxStreak} days</strong>
                </span>
              </div>
            </div>

            {/* Heatmap Grid (52 weeks x 7 days) */}
            <div className="overflow-x-auto pb-2">
              <div className="inline-block min-w-[720px] p-2 bg-slate-950/60 border border-slate-800 rounded-lg relative">
                <div className="grid grid-rows-7 grid-flow-col gap-1.5 auto-cols-max">
                  {heatmapDays.map((day, idx) => {
                    const bgColors = [
                      "bg-slate-800/70 hover:ring-1 hover:ring-slate-500",
                      "bg-emerald-950 text-emerald-300 hover:ring-1 hover:ring-emerald-400",
                      "bg-emerald-700 text-white hover:ring-1 hover:ring-emerald-300",
                      "bg-emerald-500 text-white hover:ring-1 hover:ring-emerald-200",
                      "bg-emerald-300 text-slate-900 hover:ring-1 hover:ring-white",
                    ];

                    return (
                      <div
                        key={idx}
                        onMouseEnter={() => setHoveredDay(day)}
                        onMouseLeave={() => setHoveredDay(null)}
                        className={`w-3 h-3 rounded-xs cursor-pointer transition-all duration-150 ${bgColors[day.level]}`}
                      />
                    );
                  })}
                </div>

                {/* Hover Tooltip display */}
                <div className="mt-3 pt-2 border-t border-slate-800 flex items-center justify-between text-xs text-slate-400 font-mono">
                  <div>
                    {hoveredDay ? (
                      <span className="text-slate-200 font-semibold">
                        {hoveredDay.count} submission{hoveredDay.count !== 1 ? "s" : ""} on{" "}
                        {hoveredDay.formattedDate}
                      </span>
                    ) : (
                      <span>Hover over any day square to inspect submissions count</span>
                    )}
                  </div>

                  {/* Legend */}
                  <div className="flex items-center space-x-1.5">
                    <span className="text-[11px] text-slate-500">Less</span>
                    <div className="w-2.5 h-2.5 rounded-xs bg-slate-800/70" />
                    <div className="w-2.5 h-2.5 rounded-xs bg-emerald-950" />
                    <div className="w-2.5 h-2.5 rounded-xs bg-emerald-700" />
                    <div className="w-2.5 h-2.5 rounded-xs bg-emerald-500" />
                    <div className="w-2.5 h-2.5 rounded-xs bg-emerald-300" />
                    <span className="text-[11px] text-slate-500">More</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Rating Progression Graph */}
          <div className="cp-card p-6 space-y-4">
            <div className="flex items-center justify-between border-b border-slate-800 pb-3 text-xs font-bold text-slate-200 uppercase tracking-wider font-mono">
              <span className="flex items-center space-x-2">
                <TrendingUp size={15} className="text-blue-400" />
                <span>Contest Rating Progression</span>
              </span>
              <span className="text-slate-400 font-normal">Rated Rounds History</span>
            </div>

            <div className="h-64 w-full bg-slate-950/60 border border-slate-800 rounded-lg p-3">
              {ratingHistory.length ? (
                <ResponsiveContainer width="100%" height="100%">
                  <LineChart data={ratingHistory}>
                    <XAxis dataKey="date" stroke="#64748b" fontSize={10} tickLine={false} />
                    <YAxis
                      domain={["auto", "auto"]}
                      stroke="#64748b"
                      fontSize={10}
                      tickLine={false}
                    />
                    <Tooltip
                      contentStyle={{
                        backgroundColor: "#0f172a",
                        borderColor: "#334155",
                        borderRadius: "8px",
                        color: "#f8fafc",
                        fontSize: "11px",
                      }}
                      formatter={(value, name, item) => [
                        `${value} (Δ ${item.payload.change > 0 ? "+" : ""}${item.payload.change})`,
                        "Rating",
                      ]}
                    />
                    <Line
                      type="monotone"
                      dataKey="newRating"
                      stroke="#38bdf8"
                      strokeWidth={2.5}
                      dot={{ r: 3.5, fill: "#38bdf8" }}
                    />
                  </LineChart>
                </ResponsiveContainer>
              ) : (
                <div className="h-full flex items-center justify-center text-xs text-slate-400">
                  No rated contest history yet.
                </div>
              )}
            </div>
          </div>

          {/* Problem Rating Distribution (High-Contrast Beautiful Tooltip) */}
          <div className="cp-card p-6 space-y-4">
            <div className="flex items-center justify-between border-b border-slate-800 pb-3 text-xs font-bold text-slate-200 uppercase tracking-wider font-mono">
              <span>Rating Distribution of Solved Problems</span>
              <span className="text-slate-400 font-normal">
                Total: {user.problemsSolved?.toLocaleString()} Solved
              </span>
            </div>

            <div className="h-60 w-full bg-slate-950/60 border border-slate-800 rounded-lg p-3">
              {solvedRatingDistribution.length ? (
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={solvedRatingDistribution}>
                    <XAxis dataKey="rating" stroke="#64748b" fontSize={10} tickLine={false} />
                    <YAxis stroke="#64748b" fontSize={10} tickLine={false} />
                    <Tooltip
                      content={<CustomDistributionTooltip />}
                      cursor={{ fill: "rgba(255, 255, 255, 0.05)" }}
                    />
                    <Bar dataKey="count" radius={[3, 3, 0, 0]}>
                      {solvedRatingDistribution.map((entry, index) => (
                        <Cell key={`cell-${index}`} fill={entry.color} />
                      ))}
                    </Bar>
                  </BarChart>
                </ResponsiveContainer>
              ) : (
                <div className="h-full flex items-center justify-center text-xs text-slate-400">
                  No solved problems with rating data yet.
                </div>
              )}
            </div>
          </div>
        </div>
      )}

      {/* ========================================================
          TAB 2: UNIFIED "FRIENDS WITH ME" VIEW
          ======================================================== */}
      {activeTab === "friends" && (
        <div className="space-y-6">
          <div className="lum-card-elevated p-6 sm:p-8 space-y-6">
            <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
              <div>
                <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase tracking-widest mb-2">
                  Connections
                </span>
                <h2
                  className="lum-display text-2xl font-bold flex items-center gap-2.5"
                  style={{ color: "var(--lum-ink)" }}
                >
                  <Users size={20} style={{ color: "var(--lum-secondary)" }} />
                  <span>
                    {isSelf
                      ? `Friends with Me (${friendsList.length})`
                      : `Friends with @${user.username} (${friendsList.length})`}
                  </span>
                </h2>
                <p className="text-xs mt-1" style={{ color: "var(--lum-ink-muted)" }}>
                  Your connected coding peers and contest rivals in one unified list.
                </p>
              </div>

              <div className="relative w-full sm:w-64">
                <Search
                  size={14}
                  className="absolute left-3.5 top-1/2 -translate-y-1/2"
                  style={{ color: "var(--lum-ink-subtle)" }}
                />
                <input
                  type="text"
                  placeholder="Filter by handle or name..."
                  value={friendSearch}
                  onChange={(e) => setFriendSearch(e.target.value)}
                  className="lum-input rounded-full w-full pl-9 pr-3.5 py-2 text-xs"
                />
              </div>
            </div>

            {isSelf && (
              <form
                onSubmit={handleAddFriendSubmit}
                className="flex flex-col sm:flex-row gap-2.5 p-4 rounded-2xl text-xs"
                style={{ backgroundColor: "var(--lum-surface-low)" }}
              >
                <input
                  type="text"
                  placeholder="Enter an existing username to send a friend request..."
                  value={newFriendHandle}
                  onChange={(e) => setNewFriendHandle(e.target.value)}
                  className="lum-input flex-1 px-3.5 py-2.5 font-mono text-xs"
                />
                <button
                  type="submit"
                  disabled={!newFriendHandle.trim() || friendActionBusy === "add"}
                  className="lum-btn-energy px-5 py-2.5 text-xs disabled:opacity-60"
                >
                  <UserPlus size={14} />
                  <span>{friendActionBusy === "add" ? "Sending..." : "Add Friend"}</span>
                </button>
              </form>
            )}

            {friendActionState.text && (
              <div
                role={friendActionState.type === "error" ? "alert" : "status"}
                className={`p-3.5 rounded-xl text-xs font-semibold flex items-center gap-2 ${
                  friendActionState.type === "error"
                    ? "bg-rose-950/50 text-rose-300 border border-rose-500/30"
                    : ""
                }`}
                style={
                  friendActionState.type === "error"
                    ? undefined
                    : {
                        backgroundColor: "var(--lum-primary-fixed)",
                        color: "var(--lum-on-primary-fixed)",
                      }
                }
              >
                {friendActionState.type === "error" ? (
                  <AlertCircle size={15} />
                ) : (
                  <CheckCircle size={15} />
                )}
                <span>{friendActionState.text}</span>
              </div>
            )}

            {isSelf && friendRequestsError && (
              <div
                role="alert"
                className="p-3.5 rounded-xl text-xs font-medium flex items-center gap-2 bg-rose-950/50 text-rose-300 border border-rose-500/30"
              >
                <AlertCircle size={15} />
                <span>{friendRequestsError}</span>
              </div>
            )}

            {isSelf && friendRequests.incoming.length > 0 && (
              <div
                className="p-4 rounded-2xl space-y-3 border border-blue-500/20"
                style={{ backgroundColor: "var(--lum-surface-low)" }}
              >
                <h3
                  className="text-xs font-bold uppercase tracking-wider font-mono flex items-center gap-2"
                  style={{ color: "var(--lum-ink)" }}
                >
                  <UserPlus size={14} className="text-blue-400" />
                  <span>Incoming Friend Requests ({friendRequests.incoming.length})</span>
                </h3>
                <div className="space-y-2">
                  {friendRequests.incoming.map((req) => (
                    <div
                      key={req.friendship_id ?? req.requester_username}
                      className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-3 rounded-xl border border-slate-800 bg-slate-950/40"
                    >
                      <div className="min-w-0">
                        <Link
                          to={`/profile/${req.requester_username}`}
                          className="font-mono font-bold text-sm text-blue-400 hover:underline"
                        >
                          @{req.requester_username}
                        </Link>
                        {req.created_at && (
                          <div className="text-[11px] text-slate-400">
                            Sent {formatRelativeTime(req.created_at)}
                          </div>
                        )}
                      </div>
                      <div className="flex items-center gap-2 shrink-0">
                        <button
                          type="button"
                          disabled={Boolean(friendActionBusy)}
                          onClick={() => handleAcceptRequest(req.requester_username)}
                          className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-semibold bg-emerald-600 hover:bg-emerald-500 text-white disabled:opacity-60"
                        >
                          <Check size={13} />
                          <span>Accept</span>
                        </button>
                        <button
                          type="button"
                          disabled={Boolean(friendActionBusy)}
                          onClick={() => handleRejectRequest(req.requester_username)}
                          className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 disabled:opacity-60"
                        >
                          <X size={13} />
                          <span>Reject</span>
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {isSelf && friendRequests.outgoing.length > 0 && (
              <div
                className="p-4 rounded-2xl space-y-3 border border-slate-800"
                style={{ backgroundColor: "var(--lum-surface-low)" }}
              >
                <h3
                  className="text-xs font-bold uppercase tracking-wider font-mono flex items-center gap-2"
                  style={{ color: "var(--lum-ink)" }}
                >
                  <Clock size={14} className="text-amber-400" />
                  <span>Sent Pending Requests ({friendRequests.outgoing.length})</span>
                </h3>
                <div className="space-y-2">
                  {friendRequests.outgoing.map((req) => (
                    <div
                      key={req.friendship_id ?? req.receiver_username}
                      className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-3 rounded-xl border border-slate-800 bg-slate-950/40"
                    >
                      <div className="min-w-0">
                        <Link
                          to={`/profile/${req.receiver_username}`}
                          className="font-mono font-bold text-sm text-amber-300 hover:underline"
                        >
                          @{req.receiver_username}
                        </Link>
                        {req.created_at && (
                          <div className="text-[11px] text-slate-400">
                            Pending since {formatRelativeTime(req.created_at)}
                          </div>
                        )}
                      </div>
                      <button
                        type="button"
                        disabled={Boolean(friendActionBusy)}
                        onClick={() => handleCancelRequest(req.receiver_username)}
                        className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-semibold bg-slate-800 hover:bg-rose-950/60 hover:text-rose-300 text-slate-200 border border-slate-700 disabled:opacity-60 shrink-0"
                      >
                        <X size={13} />
                        <span>Cancel</span>
                      </button>
                    </div>
                  ))}
                </div>
              </div>
            )}

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              {filteredFriends.length === 0 ? (
                <div
                  className="col-span-full py-12 text-center text-xs"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  {friendSearch.trim()
                    ? `No friends found matching "${friendSearch}".`
                    : "No friends connected yet."}
                </div>
              ) : (
                filteredFriends.map((f) => {
                  return (
                    <div
                      key={f.username}
                      className="lum-card p-5 space-y-4 flex flex-col justify-between"
                    >
                      <div className="flex items-start gap-3.5">
                        <Link
                          to={`/profile/${f.username}`}
                          className="w-12 h-12 rounded-2xl overflow-hidden flex items-center justify-center font-bold text-base shrink-0"
                          style={{
                            backgroundColor: "var(--lum-primary-fixed)",
                            color: "var(--lum-on-primary-fixed)",
                          }}
                        >
                          {f.avatar ? (
                            <img
                              src={f.avatar}
                              alt={f.username}
                              className="w-full h-full object-cover"
                            />
                          ) : (
                            <span>{f.username.slice(0, 1).toUpperCase()}</span>
                          )}
                        </Link>

                        <div className="min-w-0 flex-1">
                          <Link
                            to={`/profile/${f.username}`}
                            className={`font-bold hover:underline truncate block text-sm ${getRatingColor(f.rating)}`}
                          >
                            {f.username}
                          </Link>
                          <div
                            className="text-[11px] truncate mt-0.5"
                            style={{ color: "var(--lum-ink-muted)" }}
                          >
                            {f.displayName || f.username}
                          </div>
                          <div
                            className="text-[10px] font-mono uppercase mt-0.5"
                            style={{ color: "var(--lum-ink-muted)" }}
                          >
                            {f.rank || "Unrated"}
                          </div>
                        </div>

                        <div className="text-right shrink-0">
                          <span
                            className={`lum-display lum-tabular font-bold text-base block ${getRatingColor(f.rating)}`}
                          >
                            {f.rating}
                          </span>
                          <span
                            className="text-[10px] font-mono"
                            style={{ color: "var(--lum-ink-muted)" }}
                          >
                            rating
                          </span>
                        </div>
                      </div>

                      <div className="pt-2 flex items-center justify-between text-xs">
                        <span
                          className="text-[11px] font-mono lum-tabular"
                          style={{ color: "var(--lum-ink-muted)" }}
                        >
                          {f.since ? `Friends since ${formatDate(f.since)}` : ""}
                        </span>

                        <div className="flex items-center gap-2">
                          {isSelf && (
                            <button
                              type="button"
                              disabled={Boolean(friendActionBusy)}
                              onClick={() => handleRemoveFriend(f.username)}
                              className="lum-btn-secondary px-3 py-1 text-xs disabled:opacity-60"
                            >
                              Unfriend
                            </button>
                          )}
                          <Link
                            to={`/profile/${f.username}`}
                            className="lum-btn-water px-3 py-1 text-xs"
                          >
                            Profile
                          </Link>
                        </div>
                      </div>
                    </div>
                  );
                })
              )}
            </div>
          </div>
        </div>
      )}

      {/* ========================================================
          TAB 3: SUBMISSIONS SECTION
          ======================================================== */}
      {activeTab === "submissions" && (
        <div className="space-y-6">
          <div className="cp-card p-6 space-y-4">
            <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 border-b border-slate-800 pb-4">
              <div>
                <h2 className="text-base font-bold text-white">Recent Submissions</h2>
                <p className="text-xs text-slate-400">
                  Inspect verdict, runtime, memory, and code for @{user.username}
                </p>
              </div>

              {/* Verdict Filter Buttons */}
              <div className="flex items-center space-x-1 bg-slate-900 border border-slate-800 p-1 rounded-lg text-xs font-mono">
                {["ALL", "AC", "WA", "TLE", "QUEUE"].map((v) => (
                  <button
                    key={v}
                    onClick={() => setVerdictFilter(v)}
                    className={`px-2.5 py-1 rounded transition ${
                      verdictFilter === v
                        ? "bg-blue-600 text-white font-bold"
                        : "text-slate-400 hover:text-slate-200"
                    }`}
                  >
                    {v}
                  </button>
                ))}
              </div>
            </div>

            {/* Submissions Table */}
            <div className="overflow-x-auto">
              <table className="cp-table">
                <thead>
                  <tr>
                    <th># ID</th>
                    <th>When</th>
                    <th>Problem</th>
                    <th>Lang</th>
                    <th className="text-center">Verdict</th>
                    <th className="text-center">Time</th>
                    <th className="text-center">Memory</th>
                    <th className="text-right">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {filteredSubmissions.length === 0 ? (
                    <tr>
                      <td colSpan={8} className="text-center py-8 text-slate-400 text-xs">
                        No submissions matching filter.
                      </td>
                    </tr>
                  ) : (
                    filteredSubmissions.map((s) => {
                      const isAC = s.verdict === "AC";
                      const isQueue = s.verdict === "QUEUE" || s.verdict === "PENDING";
                      const isWrong = ["WA", "TLE", "MLE", "RE", "CE"].includes(s.verdict);

                      return (
                        <tr key={s.id}>
                          <td className="font-mono text-xs text-slate-400">{s.id}</td>
                          <td className="text-xs text-slate-400">
                            {formatRelativeTime(s.submittedAt)}
                          </td>
                          <td>
                            <Link
                              to={`/problems/${s.problemId}`}
                              className="font-bold text-slate-200 hover:text-blue-400 transition"
                            >
                              {s.problemId}. {s.problemTitle || "Problem Solution"}
                            </Link>
                          </td>
                          <td className="font-mono text-xs text-slate-300">
                            {s.language || "C++"}
                          </td>
                          <td className="text-center">
                            {isAC && (
                              <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full text-xs font-bold bg-emerald-950/60 text-emerald-400 border border-emerald-500/30">
                                <CheckCircle size={12} />
                                <span>Accepted</span>
                              </span>
                            )}
                            {isQueue && (
                              <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full text-xs font-bold bg-amber-950/60 text-amber-400 border border-amber-500/30">
                                <Clock size={12} className="animate-spin" />
                                <span>In Queue</span>
                              </span>
                            )}
                            {isWrong && (
                              <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full text-xs font-bold bg-rose-950/60 text-rose-400 border border-rose-500/30">
                                <AlertCircle size={12} />
                                <span>{getVerdictLabel(s.verdict)}</span>
                              </span>
                            )}
                          </td>
                          <td className="text-center font-mono text-xs text-slate-300">
                            {s.time ? `${s.time} ms` : "—"}
                          </td>
                          <td className="text-center font-mono text-xs text-slate-300">
                            {s.memory ? `${s.memory} KB` : "—"}
                          </td>
                          <td className="text-right">
                            <button
                              onClick={() => setSelectedSubmissionCode(s)}
                              className="px-3 py-1 bg-blue-600 hover:bg-blue-500 text-white text-xs font-semibold rounded-lg transition shadow-sm"
                            >
                              View Code
                            </button>
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}

      {/* Past Contests Tab */}
      {activeTab === "contests" && (
        <div className="space-y-6">
          <div className="cp-card overflow-hidden">
            <div className="p-4 sm:p-5 border-b border-slate-800 flex justify-between items-center text-xs">
              <div>
                <h2 className="text-sm font-bold text-slate-200 uppercase tracking-wider font-mono flex items-center space-x-2">
                  <Trophy size={16} className="text-amber-400" />
                  <span>Past Contests History &amp; Rating Calculations</span>
                </h2>
                <p className="text-xs text-slate-400 mt-0.5">
                  Complete record of rated participation, rank, old rating, new rating, and rating
                  delta (Δ)
                </p>
              </div>
              <span className="text-slate-400 font-mono text-xs">
                {pastContests.length} rated contests
              </span>
            </div>

            <div className="overflow-x-auto">
              <table className="cp-table">
                <thead>
                  <tr>
                    <th>Contest Name</th>
                    <th className="text-center">Date</th>
                    <th className="text-center">Rank</th>
                    <th className="text-center">Solved</th>
                    <th className="text-center">Old Rating</th>
                    <th className="text-center">Rating Δ</th>
                    <th className="text-center">New Rating</th>
                    <th className="text-right">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {pastContests.length === 0 ? (
                    <tr>
                      <td colSpan={8} className="text-center py-8 text-slate-400 text-xs">
                        No contest history available.
                      </td>
                    </tr>
                  ) : (
                    pastContests.map((contest) => {
                      const delta = contest.ratingChange;
                      const oldRating = contest.oldRating;
                      const newRating = contest.newRating;
                      const isPositive = delta !== null && delta >= 0;

                      return (
                        <tr key={contest.id}>
                          <td>
                            <Link
                              to={`/contests/${contest.code || contest.id}`}
                              className="font-bold text-slate-200 hover:text-blue-400 transition"
                            >
                              {contest.name}
                            </Link>
                            <span className="text-[11px] text-slate-500 block">
                              {contest.type || "Contest"}
                            </span>
                          </td>
                          <td className="text-center font-mono text-xs text-slate-400">
                            {contest.startTime ? formatDate(contest.startTime) : "—"}
                          </td>
                          <td className="text-center font-mono font-bold text-slate-200 text-sm">
                            {contest.rank ? `#${contest.rank}` : "—"}
                          </td>
                          <td className="text-center font-mono text-xs text-slate-300 font-bold">
                            {contest.solvedCount} / {contest.totalProblems}
                          </td>
                          <td className="text-center font-mono font-semibold text-slate-400 text-xs">
                            {oldRating ?? "—"}
                          </td>
                          <td className="text-center font-mono font-bold text-sm">
                            {delta === null ? (
                              "—"
                            ) : (
                              <span
                                className={`inline-block px-2 py-0.5 rounded text-xs ${
                                  isPositive
                                    ? "bg-emerald-950/60 text-emerald-400 border border-emerald-500/30"
                                    : "bg-rose-950/60 text-rose-400 border border-rose-500/30"
                                }`}
                              >
                                {isPositive ? `+${delta}` : delta}
                              </span>
                            )}
                          </td>
                          <td className="text-center font-mono font-extrabold text-sm">
                            {newRating === null ? (
                              "—"
                            ) : (
                              <span className={getRatingColor(newRating)}>{newRating}</span>
                            )}
                          </td>
                          <td className="text-right">
                            <Link
                              to={`/contests/${contest.code || contest.id}`}
                              className="px-3 py-1 bg-slate-800 hover:bg-slate-700 text-blue-400 font-semibold rounded text-xs transition inline-flex items-center space-x-1"
                            >
                              <span>Standings</span>
                              <ChevronRight size={12} />
                            </Link>
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}

      {/* ========================================================
          TAB 6: SETTINGS & ACCOUNT SECTION (Only Visible to Profile Owner)
          ======================================================== */}
      {activeTab === "settings" && isSelf && (
        <div className="space-y-6">
          {profileSuccessMsg && (
            <div className="p-4 bg-emerald-950/60 border border-emerald-500/40 rounded-xl text-emerald-300 text-xs font-semibold flex items-center space-x-2">
              <CheckCircle size={16} />
              <span>{profileSuccessMsg}</span>
            </div>
          )}

          {/* Profile Details Edit Form */}
          <div className="cp-card p-6 md:p-8 space-y-6">
            <div className="border-b border-slate-800 pb-4">
              <h2 className="text-base font-bold text-white flex items-center space-x-2">
                <Settings size={18} className="text-blue-400" />
                <span>Account &amp; Profile Information</span>
              </h2>
              <p className="text-xs text-slate-400 mt-0.5">
                Update your avatar from file, username, handle, display name, organization, country,
                and bio.
              </p>
            </div>

            {/* Hidden settings file input */}
            <input
              type="file"
              ref={settingsFileInputRef}
              accept="image/*"
              onChange={handleImageFileUpload}
              className="hidden"
            />

            {/* 1. AVATAR UPLOAD AT THE VERY TOP (FILE POPUP ONLY, NO URL) */}
            <div className="p-5 bg-slate-950/70 border border-slate-800 rounded-xl space-y-3">
              <div className="flex items-center justify-between">
                <div>
                  <h3 className="font-bold text-white text-xs uppercase font-mono tracking-wider">
                    Profile Avatar Picture
                  </h3>
                  <p className="text-[11px] text-slate-400 mt-0.5">
                    Choose an image from your computer (PNG, JPG, WebP).
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => settingsFileInputRef.current?.click()}
                  className="px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white font-bold rounded-lg text-xs flex items-center space-x-2 transition shadow-md shadow-blue-500/20"
                >
                  <Upload size={14} />
                  <span>Choose Image File...</span>
                </button>
              </div>

              <div className="flex items-center space-x-4 pt-1">
                <div
                  onClick={() => settingsFileInputRef.current?.click()}
                  className="w-16 h-16 rounded-xl bg-slate-900 border-2 border-dashed border-slate-700 hover:border-blue-500 overflow-hidden shrink-0 flex items-center justify-center cursor-pointer transition group"
                  title="Click to select image file"
                >
                  {settingsAvatar ? (
                    <img
                      src={settingsAvatar}
                      alt="preview"
                      className="w-full h-full object-cover group-hover:opacity-80 transition"
                    />
                  ) : (
                    <UserIcon className="text-slate-500" size={24} />
                  )}
                </div>

                <div className="text-xs space-y-1">
                  <div className="text-slate-300 font-semibold">Current Image Preview</div>
                  <div className="text-[11px] text-slate-500 font-mono">
                    Click the image or "Choose Image File" to open file selector.
                  </div>
                </div>
              </div>
            </div>

            <form onSubmit={handleSaveSettings} className="space-y-5 text-xs">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-5">
                {/* Username / Handle */}
                <div className="space-y-1.5">
                  <label className="font-semibold text-slate-300 block">
                    Username / Handle <span className="text-red-400">*</span>
                  </label>
                  <input
                    type="text"
                    value={settingsHandle}
                    onChange={(e) => setSettingsHandle(e.target.value)}
                    required
                    className="w-full bg-slate-950 border border-slate-700 rounded-lg px-3.5 py-2 text-white font-mono focus:outline-none focus:border-blue-500 transition"
                  />
                  <span className="text-[11px] text-slate-500">
                    Your unique competitive handle on CodeArena.
                  </span>
                </div>

                {/* Display Name */}
                <div className="space-y-1.5">
                  <label className="font-semibold text-slate-300 block">Full Display Name</label>
                  <input
                    type="text"
                    value={settingsName}
                    onChange={(e) => setSettingsName(e.target.value)}
                    className="w-full bg-slate-950 border border-slate-700 rounded-lg px-3.5 py-2 text-white focus:outline-none focus:border-blue-500 transition"
                  />
                  <span className="text-[11px] text-slate-500">
                    Real name or nickname shown on profile.
                  </span>
                </div>

                {/* Email Address */}
                <div className="space-y-1.5">
                  <label className="font-semibold text-slate-300 block">
                    Email Address <span className="text-red-400">*</span>
                  </label>
                  <input
                    type="email"
                    value={settingsEmail}
                    onChange={(e) => setSettingsEmail(e.target.value)}
                    required
                    className="w-full bg-slate-950 border border-slate-700 rounded-lg px-3.5 py-2 text-white font-mono focus:outline-none focus:border-blue-500 transition"
                  />
                </div>

                {/* Country & Flag Dropdown (All Countries, No BY) */}
                <div className="space-y-1.5">
                  <label className="font-semibold text-slate-300 block">
                    Country &amp; Flag <span className="text-red-400">*</span>
                  </label>
                  <div className="flex items-center gap-2.5">
                    <div className="w-14 h-10 rounded-lg bg-slate-950 border border-slate-700 flex items-center justify-center shrink-0 p-1">
                      <CountryFlag
                        country={settingsCountry}
                        className="w-8 h-5.5 rounded-sm shadow-md"
                      />
                    </div>
                    <select
                      value={settingsCountry}
                      onChange={(e) => {
                        const selected = COUNTRIES.find((c) => c.name === e.target.value);
                        if (selected) {
                          setSettingsCountry(selected.name);
                        }
                      }}
                      className="flex-1 bg-slate-950 border border-slate-700 rounded-lg px-3.5 py-2.5 text-white focus:outline-none focus:border-blue-500 text-xs font-semibold"
                    >
                      {COUNTRIES.map((c) => (
                        <option key={c.name} value={c.name} className="bg-slate-900 text-white">
                          {c.name}
                        </option>
                      ))}
                    </select>
                  </div>
                  <span className="text-[11px] text-slate-500">
                    Select country from the world list. Flag updates automatically.
                  </span>
                </div>

                {/* University / Organization */}
                <div className="space-y-1.5 sm:col-span-2">
                  <label className="font-semibold text-slate-300 block">
                    University / Organization / Workplace
                  </label>
                  <input
                    type="text"
                    value={settingsUniversity}
                    onChange={(e) => setSettingsUniversity(e.target.value)}
                    className="w-full bg-slate-950 border border-slate-700 rounded-lg px-3.5 py-2 text-white focus:outline-none focus:border-blue-500"
                  />
                </div>

                {/* Bio / About */}
                <div className="space-y-1.5 sm:col-span-2">
                  <label className="font-semibold text-slate-300 block">Biography / Status</label>
                  <textarea
                    rows={3}
                    value={settingsBio}
                    onChange={(e) => setSettingsBio(e.target.value)}
                    placeholder="Tell other competitors about yourself..."
                    className="w-full bg-slate-950 border border-slate-700 rounded-lg px-3.5 py-2 text-white focus:outline-none focus:border-blue-500 leading-relaxed"
                  />
                </div>
              </div>

              {profileSaveError && (
                <div className="p-3 rounded-lg bg-rose-950/60 border border-rose-500/40 text-rose-300 text-xs flex items-center gap-2">
                  <AlertCircle size={14} className="shrink-0" />
                  <span>{profileSaveError}</span>
                </div>
              )}

              <div className="pt-2">
                <button
                  type="submit"
                  disabled={savingProfile}
                  className="px-5 py-2.5 bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white font-bold rounded-lg transition shadow-md shadow-blue-500/20"
                >
                  {savingProfile ? "Saving..." : "Save Profile Changes"}
                </button>
              </div>
            </form>
          </div>

          {/* Change Password Card */}
          <div className="cp-card p-6 md:p-8 space-y-6">
            <div className="border-b border-slate-800 pb-4">
              <h2 className="text-base font-bold text-white flex items-center space-x-2">
                <Lock size={18} className="text-amber-400" />
                <span>Change Password</span>
              </h2>
              <p className="text-xs text-slate-400 mt-0.5">
                Keep your CodeArena account secure by updating your password regularly.
              </p>
            </div>

            {passwordMsg.text && (
              <div
                className={`p-3 rounded-lg text-xs font-semibold flex items-center space-x-2 ${
                  passwordMsg.type === "error"
                    ? "bg-rose-950/60 text-rose-400 border border-rose-500/30"
                    : "bg-emerald-950/60 text-emerald-400 border border-emerald-500/30"
                }`}
              >
                {passwordMsg.type === "error" ? (
                  <AlertCircle size={15} />
                ) : (
                  <CheckCircle size={15} />
                )}
                <span>{passwordMsg.text}</span>
              </div>
            )}

            <form onSubmit={handlePasswordChange} className="space-y-4 max-w-lg text-xs">
              <div className="space-y-1.5">
                <label className="font-semibold text-slate-300 block">
                  Current Password <span className="text-red-400">*</span>
                </label>
                <input
                  type="password"
                  value={currentPassword}
                  onChange={(e) => setCurrentPassword(e.target.value)}
                  placeholder="••••••••••••"
                  className="w-full bg-slate-950 border border-slate-700 rounded-lg px-3.5 py-2 text-white font-mono focus:outline-none focus:border-blue-500"
                />
              </div>

              <div className="space-y-1.5">
                <label className="font-semibold text-slate-300 block">
                  New Password <span className="text-red-400">*</span>
                </label>
                <input
                  type="password"
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  placeholder="At least 6 characters"
                  className="w-full bg-slate-950 border border-slate-700 rounded-lg px-3.5 py-2 text-white font-mono focus:outline-none focus:border-blue-500"
                />
              </div>

              <div className="space-y-1.5">
                <label className="font-semibold text-slate-300 block">
                  Confirm New Password <span className="text-red-400">*</span>
                </label>
                <input
                  type="password"
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                  placeholder="Re-enter new password"
                  className="w-full bg-slate-950 border border-slate-700 rounded-lg px-3.5 py-2 text-white font-mono focus:outline-none focus:border-blue-500"
                />
              </div>

              <div className="pt-2">
                <button
                  type="submit"
                  className="px-5 py-2.5 bg-amber-600 hover:bg-amber-500 text-white font-bold rounded-lg transition shadow-md shadow-amber-500/20"
                >
                  Update Password
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Enlarged VSCode Syntax Highlighted Code Viewer Modal */}
      {selectedSubmissionCode && (
        <CodeViewerModal
          submission={selectedSubmissionCode}
          onClose={() => setSelectedSubmissionCode(null)}
        />
      )}
    </div>
  );
}
