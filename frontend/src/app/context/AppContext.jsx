import { createContext, useContext, useReducer, useEffect, useCallback } from "react";
import api, { clearAuthToken, getAuthToken, setAuthToken } from "../services/api";
import mockData, {
  users as initialUsers,
  problems as initialProblems,
  contests as initialContests,
  submissions as initialSubmissions,
  blogs as initialBlogs,
  contributedDivs as initialContributedDivs,
  contributedProblems as initialContributedProblems,
} from "../data/mockData";

const MOCK_STUDENT = {
  id: "u1",
  username: "tourist",
  displayName: "Gennady Korotkevich",
  email: "tourist@cp.dev",
  avatar:
    "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=150&auto=format&fit=crop&q=80",
  country: "Belarus",
  flag: "🇧🇾",
  university: "ITMO University",
  rating: 3822,
  maxRating: 3979,
  rank: "Legendary Grandmaster",
  globalRank: 1,
  problemsSolved: 2847,
  contestsParticipated: 312,
  streak: 47,
  joinedDate: "2019-03-15",
  friends: ["jiangly", "ksun48", "Um_nik", "Benq"],
  bio: "Competitive programmer. Multiple ACM-ICPC and Google Code Jam champion.",
  contribution: 148,
  hideFriendsAdded: false,
  hideWhoAddedMe: false,
};

const MOCK_TEACHER = {
  id: "t1",
  username: "prof_algorithms",
  displayName: "Dr. Ahmed Hassan",
  email: "ahmed@cp.dev",
  avatar:
    "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=150&auto=format&fit=crop&q=80",
  country: "Egypt",
  flag: "🇪🇬",
  university: "Cairo University",
  rating: 2100,
  maxRating: 2350,
  rank: "Master",
  totalStudents: 234,
  coursesCreated: 5,
  friends: ["tourist", "Petar_CP"],
  bio: "Algorithms professor & competitive programming coach.",
  contribution: 82,
};

const MOCK_ADMIN = {
  id: "a1",
  username: "admin",
  displayName: "Platform Admin",
  email: "admin@cp.dev",
  avatar:
    "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?w=150&auto=format&fit=crop&q=80",
  role: "admin",
  rating: 3000,
  maxRating: 3000,
  rank: "Legendary Grandmaster",
  country: "International",
  flag: "🌐",
  university: "CodeArena Operations Team",
  friends: ["tourist", "jiangly", "prof_algorithms"],
  bio: "Lead system administrator and problem curator.",
  contribution: 512,
  joinedDate: "2018-01-01",
};

const USER_MAP = {
  student: MOCK_STUDENT,
  teacher: MOCK_TEACHER,
  admin: MOCK_ADMIN,
};

const EMPTY_AUTH_USER = {
  id: "",
  username: "",
  displayName: "",
  email: "",
  avatar: null,
  country: "",
  flag: "",
  university: "",
  rating: 0,
  maxRating: 0,
  rank: "Unrated",
  globalRank: 0,
  problemsSolved: 0,
  contestsParticipated: 0,
  streak: 0,
  joinedDate: "",
  friends: [],
  followers: [],
  bio: "",
  contribution: 0,
  hideFriendsAdded: false,
  hideWhoAddedMe: false,
};

const savedPlatformMode =
  typeof window !== "undefined"
    ? localStorage.getItem("cp_platform_mode") || "competitive"
    : "competitive";

const savedTheme =
  typeof window !== "undefined" ? localStorage.getItem("codearena_theme") || "black" : "black";

const initialAuthToken = getAuthToken();

const initialState = {
  platformMode: savedPlatformMode, // 'competitive' | 'education'
  theme: savedTheme, // 'black' | 'light'
  authToken: initialAuthToken,
  isAuthenticated: false,
  authChecked: !initialAuthToken,
  authError: "",
  currentUser: MOCK_STUDENT,
  userRole: "student",
  sidebarOpen: true,
  favorites: ["1A", "3A"],
  submissions: initialSubmissions || [],
  blogs: initialBlogs || [],
  contributedDivs: initialContributedDivs || [],
  contributedProblems: initialContributedProblems || [],
  contests: initialContests || [],
  problems: initialProblems || [],
  users: initialUsers || [],
  notifications: [
    {
      id: "notif-1",
      title: "Contest Announcement",
      body: "CodeArena Global Round 42 begins in 1 hour.",
      read: false,
    },
    {
      id: "notif-2",
      title: "Problem 1A Accepted",
      body: "Your submission passed all tests in 78ms.",
      read: false,
    },
  ],
};

function appReducer(state, action) {
  switch (action.type) {
    case "SET_PLATFORM_MODE":
      if (typeof window !== "undefined") {
        localStorage.setItem("cp_platform_mode", action.payload);
      }
      return {
        ...state,
        platformMode: action.payload,
      };
    case "SET_THEME":
      if (typeof window !== "undefined") {
        localStorage.setItem("codearena_theme", action.payload);
      }
      return {
        ...state,
        theme: action.payload,
      };
    case "SET_ROLE":
      return {
        ...state,
        userRole: action.payload,
        currentUser: USER_MAP[action.payload] || MOCK_STUDENT,
      };
    case "UPDATE_PROFILE":
      return {
        ...state,
        currentUser: {
          ...state.currentUser,
          ...action.payload,
        },
      };
    case "TOGGLE_FRIEND": {
      const targetHandle = String(action.payload || "").trim();
      const targetLower = targetHandle.toLowerCase();
      const currentFriends = state.currentUser.friends || [];
      const currentFollowers = state.currentUser.followers || [];
      const hasFriend = currentFriends.some((f) => String(f).toLowerCase() === targetLower);
      const hasFollower = currentFollowers.some((f) => String(f).toLowerCase() === targetLower);
      if (hasFriend || hasFollower) {
        return {
          ...state,
          currentUser: {
            ...state.currentUser,
            friends: currentFriends.filter((f) => String(f).toLowerCase() !== targetLower),
            followers: currentFollowers.filter((f) => String(f).toLowerCase() !== targetLower),
          },
        };
      }
      return {
        ...state,
        currentUser: {
          ...state.currentUser,
          friends: [...currentFriends, targetHandle],
        },
      };
    }
    case "SET_FRIENDS": {
      return {
        ...state,
        currentUser: {
          ...state.currentUser,
          friends: Array.isArray(action.payload) ? action.payload : [],
        },
      };
    }
    case "TOGGLE_FAVORITE": {
      const probId = action.payload;
      const current = state.favorites || [];
      const exists = current.includes(probId);
      const newFavorites = exists ? current.filter((id) => id !== probId) : [...current, probId];
      return {
        ...state,
        favorites: newFavorites,
      };
    }
    case "ADD_SUBMISSION": {
      const newSub = action.payload;
      return {
        ...state,
        submissions: [newSub, ...state.submissions],
      };
    }
    case "SUBMIT_BLOG": {
      return {
        ...state,
        blogs: [action.payload, ...state.blogs],
      };
    }
    case "APPROVE_BLOG": {
      const blogId = action.payload;
      return {
        ...state,
        blogs: state.blogs.map((b) => (b.id === blogId ? { ...b, status: "approved" } : b)),
      };
    }
    case "REJECT_BLOG": {
      const blogId = action.payload;
      return {
        ...state,
        blogs: state.blogs.map((b) => (b.id === blogId ? { ...b, status: "rejected" } : b)),
      };
    }
    case "ADD_BLOG_COMMENT": {
      const { blogId, comment } = action.payload;
      return {
        ...state,
        blogs: state.blogs.map((b) => {
          if (b.id !== blogId) return b;
          const comments = b.comments || [];
          return {
            ...b,
            commentsCount: (b.commentsCount || 0) + 1,
            comments: [comment, ...comments],
          };
        }),
      };
    }
    case "SUBMIT_CONTRIBUTED_PROBLEM": {
      return {
        ...state,
        contributedProblems: [action.payload, ...state.contributedProblems],
      };
    }
    case "APPROVE_CONTRIBUTED_PROBLEM": {
      const probId = action.payload;
      const targetProb = state.contributedProblems.find((p) => p.id === probId);
      const updatedList = state.contributedProblems.map((p) =>
        p.id === probId ? { ...p, status: "approved" } : p,
      );
      // Also add to public problems list if not already present
      const alreadyInProblems = state.problems.some((p) => p.id === probId);
      const newProblems =
        !alreadyInProblems && targetProb
          ? [
              {
                id: targetProb.id,
                title: targetProb.title,
                rating: targetProb.difficulty,
                tags: targetProb.tags || ["ad-hoc"],
                timeLimit: targetProb.timeLimit || "2.0s",
                memoryLimit: targetProb.memoryLimit || "256MB",
                author: targetProb.author,
                solvedCount: 0,
                description: targetProb.statement,
              },
              ...state.problems,
            ]
          : state.problems;
      return {
        ...state,
        contributedProblems: updatedList,
        problems: newProblems,
      };
    }
    case "REJECT_CONTRIBUTED_PROBLEM": {
      return {
        ...state,
        contributedProblems: state.contributedProblems.map((p) =>
          p.id === action.payload ? { ...p, status: "rejected" } : p,
        ),
      };
    }
    case "SUBMIT_CONTRIBUTED_DIV": {
      return {
        ...state,
        contributedDivs: [action.payload, ...state.contributedDivs],
      };
    }
    case "APPROVE_CONTRIBUTED_DIV": {
      const divId = action.payload;
      const targetDiv = state.contributedDivs.find((d) => d.id === divId);
      const updatedDivs = state.contributedDivs.map((d) =>
        d.id === divId ? { ...d, status: "approved" } : d,
      );
      // Also add to active/upcoming contests list
      const alreadyInContests = state.contests.some((c) => c.id === divId);
      const newContests =
        !alreadyInContests && targetDiv
          ? [
              {
                id: targetDiv.id,
                name: targetDiv.name,
                type: targetDiv.divLevel,
                status: "upcoming",
                startTime:
                  targetDiv.scheduledDate || new Date(Date.now() + 86400000 * 3).toISOString(),
                duration: 7200000,
                problems: targetDiv.problems || ["1A", "2A", "3A"],
                participantCount: 0,
                rated: true,
                description: targetDiv.description,
                registered: false,
              },
              ...state.contests,
            ]
          : state.contests;
      return {
        ...state,
        contributedDivs: updatedDivs,
        contests: newContests,
      };
    }
    case "REJECT_CONTRIBUTED_DIV": {
      return {
        ...state,
        contributedDivs: state.contributedDivs.map((d) =>
          d.id === action.payload ? { ...d, status: "rejected" } : d,
        ),
      };
    }
    case "TOGGLE_BAN_USER": {
      const userId = action.payload;
      return {
        ...state,
        users: state.users.map((u) =>
          u.id === userId ? { ...u, status: u.status === "banned" ? "active" : "banned" } : u,
        ),
      };
    }
    case "UPDATE_USER_ROLE": {
      const { userId, role } = action.payload;
      return {
        ...state,
        users: state.users.map((u) => (u.id === userId ? { ...u, role } : u)),
      };
    }
    case "TOGGLE_SIDEBAR":
      return { ...state, sidebarOpen: !state.sidebarOpen };
    case "SET_SIDEBAR":
      return { ...state, sidebarOpen: action.payload };
    case "SET_NOTIFICATIONS":
      return { ...state, notifications: action.payload };
    case "ADD_NOTIFICATION":
      return { ...state, notifications: [action.payload, ...state.notifications] };
    case "AUTH_SUCCESS": {
      const { token, user } = action.payload;
      const mappedRole =
        String(user?.role || "").trim().toLowerCase() === "admin" ? "admin" : "student";
      return {
        ...state,
        authToken: token,
        isAuthenticated: true,
        authChecked: true,
        authError: "",
        userRole: mappedRole,
        currentUser: {
          ...EMPTY_AUTH_USER,
          ...user,
        },
      };
    }
    case "AUTH_LOGOUT":
      return {
        ...state,
        authToken: "",
        isAuthenticated: false,
        authChecked: true,
        authError: "",
      };
    case "AUTH_CHECKED":
      return {
        ...state,
        authChecked: true,
        authError: "",
      };
    case "AUTH_ERROR":
      return {
        ...state,
        authChecked: true,
        authError: action.payload || "Unable to verify session. Please retry.",
      };
    case "AUTH_CHECKING":
      return {
        ...state,
        authChecked: false,
        authError: "",
      };
    default:
      return state;
  }
}

const AppContext = createContext(null);

export function AppProvider({ children }) {
  const [state, dispatch] = useReducer(appReducer, initialState);

  const hydrateCurrentUserProfile = useCallback(async (username, token, signal) => {
    if (!username || !token) return;
    try {
      const profile = await api.getProfile(username, { token, signal });
      if (signal?.aborted || !profile?.user) return;
      dispatch({ type: "UPDATE_PROFILE", payload: profile.user });
    } catch {
      // Keep auth user summary if full profile fetch fails or is unavailable
    }
    try {
      const data = await api.getFriends({ token, signal });
      if (signal?.aborted || !Array.isArray(data?.friends)) return;
      dispatch({
        type: "SET_FRIENDS",
        payload: data.friends.map((f) => f.username).filter(Boolean),
      });
    } catch {
      // Keep profile friends if friends endpoint is unavailable
    }
  }, []);

  const loginSuccess = useCallback(
    (authResult) => {
      const token = authResult?.token || "";
      const user = authResult?.user || null;
      if (!token || !user) return;
      setAuthToken(token);
      dispatch({ type: "AUTH_SUCCESS", payload: { token, user } });
      hydrateCurrentUserProfile(user.username, token);
    },
    [hydrateCurrentUserProfile],
  );

  const logout = useCallback(() => {
    clearAuthToken();
    dispatch({ type: "AUTH_LOGOUT" });
  }, []);

  const verifyStoredSession = useCallback(
    (signal) => {
      const token = getAuthToken();
      if (!token) {
        dispatch({ type: "AUTH_CHECKED" });
        return;
      }

      dispatch({ type: "AUTH_CHECKING" });
      api
        .getCurrentUser({ token, signal })
        .then((user) => {
          if (signal?.aborted) return;
          if (!user) {
            clearAuthToken();
            dispatch({ type: "AUTH_LOGOUT" });
            return;
          }
          dispatch({ type: "AUTH_SUCCESS", payload: { token, user } });
          hydrateCurrentUserProfile(user.username, token, signal);
        })
        .catch((err) => {
          if (signal?.aborted || err?.name === "AbortError") return;
          if (err?.status === 401 || err?.status === 403) {
            clearAuthToken();
            dispatch({ type: "AUTH_LOGOUT" });
            return;
          }
          dispatch({
            type: "AUTH_ERROR",
            payload: err?.message || "Unable to reach the server. Please retry.",
          });
        });
    },
    [hydrateCurrentUserProfile],
  );

  useEffect(() => {
    const controller = new AbortController();
    verifyStoredSession(controller.signal);
    return () => controller.abort();
  }, [verifyStoredSession]);

  const retryAuth = useCallback(() => {
    verifyStoredSession();
  }, [verifyStoredSession]);

  useEffect(() => {
    if (typeof document !== "undefined") {
      document.documentElement.classList.toggle("theme-black", state.theme === "black");
    }
  }, [state.theme]);

  const setPlatformMode = (mode) => dispatch({ type: "SET_PLATFORM_MODE", payload: mode });
  const setTheme = useCallback(
    (nextTheme) => dispatch({ type: "SET_THEME", payload: nextTheme }),
    [],
  );
  const toggleTheme = useCallback(
    () => dispatch({ type: "SET_THEME", payload: state.theme === "black" ? "light" : "black" }),
    [state.theme],
  );
  const setRole = (role) => dispatch({ type: "SET_ROLE", payload: role });
  const updateProfile = useCallback(
    async (data) => {
      const token = state.authToken || getAuthToken();
      if (state.isAuthenticated && token) {
        const updated = await api.updateProfile(state.currentUser?.username, data, { token });
        if (updated?.user) {
          dispatch({ type: "UPDATE_PROFILE", payload: updated.user });
          return updated;
        }
      }
      dispatch({ type: "UPDATE_PROFILE", payload: data });
      return null;
    },
    [state.isAuthenticated, state.authToken, state.currentUser?.username],
  );
  const setCurrentUserFriends = useCallback((usernames) => {
    dispatch({ type: "SET_FRIENDS", payload: usernames });
  }, []);

  const toggleFriend = useCallback(
    async (handle) => {
      const token = state.authToken || getAuthToken();
      const handleTrimmed = String(handle || "").trim();
      if (!handleTrimmed) throw new Error("Username is required.");

      if (!state.isAuthenticated || !token) {
        throw new Error("Please sign in to send or manage friend requests.");
      }

      const targetLower = handleTrimmed.toLowerCase();
      const acceptedHandles = [
        ...(state.currentUser?.friends || []),
        ...(state.currentUser?.followers || []),
      ];
      const isFriend = acceptedHandles.some((f) => String(f).toLowerCase() === targetLower);

      if (isFriend) {
        await api.removeFriend(handleTrimmed, { token });
        dispatch({ type: "TOGGLE_FRIEND", payload: handleTrimmed });
        return { status: "removed" };
      }

      const request = await api.sendFriendRequest(handleTrimmed, { token });
      return { status: request?.status || "pending", request };
    },
    [state.isAuthenticated, state.authToken, state.currentUser?.friends, state.currentUser?.followers],
  );
  const toggleFavorite = (probId) => dispatch({ type: "TOGGLE_FAVORITE", payload: probId });
  const addSubmission = (sub) => dispatch({ type: "ADD_SUBMISSION", payload: sub });

  // Blogs
  const submitBlog = (blog) => dispatch({ type: "SUBMIT_BLOG", payload: blog });
  const approveBlog = (id) => dispatch({ type: "APPROVE_BLOG", payload: id });
  const rejectBlog = (id) => dispatch({ type: "REJECT_BLOG", payload: id });
  const addBlogComment = (blogId, comment) =>
    dispatch({ type: "ADD_BLOG_COMMENT", payload: { blogId, comment } });

  // Contributions
  const submitProblem = (prob) => dispatch({ type: "SUBMIT_CONTRIBUTED_PROBLEM", payload: prob });
  const approveProblem = (id) => dispatch({ type: "APPROVE_CONTRIBUTED_PROBLEM", payload: id });
  const rejectProblem = (id) => dispatch({ type: "REJECT_CONTRIBUTED_PROBLEM", payload: id });

  const submitDiv = (div) => dispatch({ type: "SUBMIT_CONTRIBUTED_DIV", payload: div });
  const approveDiv = (id) => dispatch({ type: "APPROVE_CONTRIBUTED_DIV", payload: id });
  const rejectDiv = (id) => dispatch({ type: "REJECT_CONTRIBUTED_DIV", payload: id });

  // Admin User controls
  const toggleBanUser = (userId) => dispatch({ type: "TOGGLE_BAN_USER", payload: userId });
  const updateUserRole = (userId, role) =>
    dispatch({ type: "UPDATE_USER_ROLE", payload: { userId, role } });

  const toggleSidebar = () => dispatch({ type: "TOGGLE_SIDEBAR" });
  const setSidebar = (open) => dispatch({ type: "SET_SIDEBAR", payload: open });
  const addNotification = (notif) => dispatch({ type: "ADD_NOTIFICATION", payload: notif });

  const changePassword = (oldPass, newPass) => {
    return new Promise((resolve, reject) => {
      setTimeout(() => {
        if (!oldPass) {
          reject(new Error("Current password is required."));
        } else if (newPass.length < 6) {
          reject(new Error("New password must be at least 6 characters."));
        } else {
          resolve({ success: true });
        }
      }, 500);
    });
  };

  const value = {
    ...state,
    loginSuccess,
    logout,
    retryAuth,
    setPlatformMode,
    setTheme,
    toggleTheme,
    setRole,
    updateProfile,
    setCurrentUserFriends,
    toggleFriend,
    toggleFavorite,
    addSubmission,
    submitBlog,
    approveBlog,
    rejectBlog,
    addBlogComment,
    submitProblem,
    approveProblem,
    rejectProblem,
    submitDiv,
    approveDiv,
    rejectDiv,
    toggleBanUser,
    updateUserRole,
    changePassword,
    toggleSidebar,
    setSidebar,
    addNotification,
  };

  return <AppContext.Provider value={value}>{children}</AppContext.Provider>;
}

export function useApp() {
  const ctx = useContext(AppContext);
  if (!ctx) throw new Error("useApp must be used within AppProvider");
  return ctx;
}
