import mockData from "../data/mockData.js";
import { getRankTitle } from "../utils/helpers.js";

const { contests, contestStandings, courses, lessons, assignments, users } = mockData;

const delay = (ms = 150) => new Promise((res) => setTimeout(res, ms));

const API_BASE_URL = (import.meta?.env?.VITE_API_BASE_URL || "").replace(/\/$/, "");
const WS_BASE_URL = (
  import.meta?.env?.VITE_WS_BASE_URL ||
  (API_BASE_URL ? API_BASE_URL.replace(/^http/i, "ws") : "ws://localhost:8080")
).replace(/\/$/, "");

export function buildContestWebSocketURL(contestId, ticket) {
  return `${WS_BASE_URL}/api/ws/contests/${encodeURIComponent(contestId)}?ticket=${encodeURIComponent(ticket)}`;
}

export const AUTH_TOKEN_KEY = "codearena_token";

export function getAuthToken() {
  if (typeof window === "undefined") return "";
  return (
    localStorage.getItem(AUTH_TOKEN_KEY) ||
    localStorage.getItem("auth_token") ||
    localStorage.getItem("token") ||
    ""
  );
}

export function setAuthToken(token) {
  if (typeof window === "undefined") return;
  if (token) {
    localStorage.setItem(AUTH_TOKEN_KEY, token);
  }
}

export function clearAuthToken() {
  if (typeof window === "undefined") return;
  localStorage.removeItem(AUTH_TOKEN_KEY);
  localStorage.removeItem("auth_token");
  localStorage.removeItem("token");
}

const RETRYABLE_STATUSES = new Set([502, 503, 504]);

async function requestJSON(
  path,
  { method = "GET", body, headers = {}, token, signal, retries } = {},
) {
  const authToken = token ?? getAuthToken();
  const requestHeaders = {
    Accept: "application/json",
    ...headers,
  };
  if (body !== undefined && !requestHeaders["Content-Type"]) {
    requestHeaders["Content-Type"] = "application/json";
  }
  if (authToken && !requestHeaders.Authorization) {
    requestHeaders.Authorization = `Bearer ${authToken}`;
  }

  const maxRetries =
    typeof retries === "number" ? retries : String(method).toUpperCase() === "GET" ? 2 : 0;

  let lastError = null;
  for (let attempt = 0; attempt <= maxRetries; attempt += 1) {
    if (signal?.aborted) {
      const abortErr = new Error("Aborted");
      abortErr.name = "AbortError";
      throw abortErr;
    }

    try {
      const response = await fetch(`${API_BASE_URL}${path}`, {
        method,
        headers: requestHeaders,
        body:
          body !== undefined ? (typeof body === "string" ? body : JSON.stringify(body)) : undefined,
        signal,
      });

      let payload = null;
      try {
        payload = await response.json();
      } catch {
        payload = null;
      }

      if (!response.ok) {
        const err = new Error(
          payload?.error?.message || `Request failed with status ${response.status}`,
        );
        err.status = response.status;
        err.code = payload?.error?.code;
        if (attempt < maxRetries && RETRYABLE_STATUSES.has(response.status)) {
          lastError = err;
          await new Promise((res) => setTimeout(res, 300 * (attempt + 1)));
          continue;
        }
        throw err;
      }

      return payload;
    } catch (err) {
      if (err?.name === "AbortError" || signal?.aborted) {
        throw err;
      }
      const isNetworkError = err instanceof TypeError || err?.status == null;
      if (attempt < maxRetries && isNetworkError) {
        lastError = err;
        await new Promise((res) => setTimeout(res, 300 * (attempt + 1)));
        continue;
      }
      throw err;
    }
  }

  throw lastError || new Error("Request failed");
}

function formatTimeLimit(ms) {
  const value = ms ?? 2000;
  return value % 1000 === 0 ? `${(value / 1000).toFixed(1)}s` : `${value}ms`;
}

export function mapBackendProblem(p) {
  const rating = p.difficulty_rating ?? 0;
  let difficulty = "easy";
  if (rating >= 2000) difficulty = "hard";
  else if (rating >= 1400) difficulty = "medium";

  const timeLimitMs = p.time_limit_ms ?? 2000;
  const memoryLimitMb = p.memory_limit_mb ?? 256;

  return {
    problemId: p.problem_id,
    id: p.problem_code || String(p.problem_id),
    problemCode: p.problem_code || "",
    slug: p.slug || "",
    title: p.title || "",
    statement: p.statement || "",
    inputSpec: p.input_format || "",
    outputSpec: p.output_format || "",
    constraints: p.constraints || "",
    rating,
    difficulty,
    division: p.target_division || "",
    timeLimitMs,
    memoryLimitMb,
    timeLimit: formatTimeLimit(timeLimitMs),
    memoryLimit: `${memoryLimitMb} MB`,
    status: p.status || "approved",
    author: p.author || "",
    authorRating: p.author_rating ?? null,
    createdAt: p.created_at || null,
    tags: Array.isArray(p.tags) ? p.tags : [],
    examples: Array.isArray(p.examples)
      ? p.examples.map((ex) => ({
          id: ex.example_id,
          input: ex.input_data ?? "",
          output: ex.expected_output ?? "",
          explanation: ex.explanation || "",
        }))
      : [],
    submissions: p.submissions_count ?? 0,
    accepted: p.accepted_count ?? 0,
    userStatus: p.user_status || null,
    solvedByUser: p.user_status === "solved",
    attempted: p.user_status === "attempted",
  };
}

export function mapBackendLeaderboardUser(u) {
  return {
    id: String(u.user_id),
    userId: u.user_id,
    username: u.username,
    displayName: u.display_name || u.username,
    role: u.role || "User",
    isActive: u.is_active ?? true,
    rating: u.rating ?? 0,
    maxRating: u.max_rating ?? 0,
    rankTitle: u.rank_title || "",
    lastRatingChange: u.last_rating_change ?? null,
    lastRatedAt: u.last_rated_at || null,
    contribution: u.contribution_score ?? 0,
    avatar: u.avatar_url || null,
    country: u.country_code || "",
    university: u.university || "",
    globalRank: u.global_rank ?? 0,
    problemsSolved: u.problems_solved ?? 0,
    contestsParticipated: u.contests_participated ?? 0,
  };
}

export function mapBackendContest(c) {
  const durationMinutes = c.duration_minutes ?? 0;
  return {
    id: c.contest_code || String(c.contest_id),
    contestId: c.contest_id,
    contestCode: c.contest_code || "",
    name: c.contest_name || "",
    description: c.description || "",
    type: c.contest_type || "",
    startTime: c.start_time,
    endTime: c.end_time,
    durationMinutes,
    duration: durationMinutes * 60 * 1000,
    isRated: Boolean(c.is_rated),
    scoringType: c.scoring_type || "ICPC",
    reviewStatus: c.review_status || "approved",
    status: c.status || "upcoming",
    author: c.author || "",
    authorRating: c.author_rating ?? 0,
    createdAt: c.created_at || null,
    participantCount: c.participant_count ?? 0,
    problems: Array.isArray(c.problems) ? c.problems : [],
    registered: Boolean(c.registered),
    yourRank: c.your_rank ?? null,
    ratingChange: c.rating_change ?? null,
    ratingsFinalized: Boolean(c.ratings_finalized),
  };
}

export function mapBackendContestProblem(p) {
  return {
    problemId: p.problem_id,
    id: p.problem_code || String(p.problem_id),
    problemCode: p.problem_code || "",
    label: p.label || "",
    title: p.title || "",
    displayOrder: p.display_order ?? 0,
    score: p.max_score ?? 500,
    timeLimitMs: p.time_limit_ms ?? 2000,
    memoryLimitMs: p.memory_limit_mb ?? 256,
    solvedCount: p.solved_count ?? 0,
  };
}

export function mapBackendStandingRow(row) {
  return {
    rank: row.rank ?? 0,
    userId: row.user_id,
    username: row.username,
    country: row.country_code || "",
    rating: row.rating ?? 0,
    rankTitle: row.rank_title || "",
    oldRating: row.old_rating ?? null,
    newRating: row.new_rating ?? null,
    ratingChange: row.rating_change ?? null,
    oldRankTitle: row.old_rank_title || "",
    newRankTitle: row.new_rank_title || "",
    rankChanged: Boolean(row.rank_changed),
    solved: row.solved ?? 0,
    penalty: row.penalty ?? 0,
    totalScore: row.total_score ?? 0,
    problemResults: row.problem_results || {},
  };
}

export function mapBackendContestRatingUpdate(u) {
  return {
    userId: u.user_id,
    username: u.username,
    rank: u.rank ?? 0,
    expectedRank: u.expected_rank ?? null,
    oldRating: u.old_rating ?? 0,
    newRating: u.new_rating ?? 0,
    change: u.change ?? 0,
    maxRating: u.max_rating ?? 0,
    performance: u.performance ?? null,
    oldRankTitle: u.old_rank_title || "",
    newRankTitle: u.new_rank_title || "",
    rankChanged: Boolean(u.rank_changed),
  };
}

export function mapBackendParticipant(p) {
  return {
    userId: p.user_id,
    username: p.username,
    rating: p.rating ?? 0,
    rankTitle: p.rank_title || "",
    registeredAt: p.registered_at || "",
  };
}

export function mapBackendAuthUser(u) {
  if (!u) return null;
  return {
    id: String(u.user_id),
    userId: u.user_id,
    username: u.username,
    displayName: u.display_name || u.username,
    email: u.email || "",
    role: u.role || "User",
    isActive: u.is_active ?? true,
    isEmailVerified: u.is_email_verified ?? false,
    rating: u.rating ?? 0,
    maxRating: u.max_rating ?? 0,
  };
}

export function mapBackendBlogComment(c) {
  return {
    id: String(c.comment_id),
    commentId: c.comment_id,
    blogId: c.blog_id,
    userId: c.user_id,
    author: c.author || "",
    authorRating: c.author_rating ?? 0,
    authorAvatar: c.author_avatar || null,
    text: c.content || "",
    content: c.content || "",
    upvotes: c.upvotes_count ?? 0,
    likedByMe: Boolean(c.liked_by_me),
    date: c.created_at || "",
    createdAt: c.created_at || "",
  };
}

export function mapBackendBlog(b) {
  return {
    id: String(b.blog_id),
    blogId: b.blog_id,
    authorId: b.author_id,
    author: b.author || "",
    authorRating: b.author_rating ?? 0,
    authorAvatar: b.author_avatar || null,
    contestId: b.contest_id ?? null,
    title: b.title || "",
    category: b.category || "Community",
    summary: b.summary || "",
    content: b.content || "",
    status: b.status || "pending",
    date: b.published_at || b.created_at || "",
    publishedAt: b.published_at || null,
    createdAt: b.created_at || "",
    updatedAt: b.updated_at || "",
    tags: Array.isArray(b.tags) ? b.tags : [],
    likesCount: b.likes_count ?? 0,
    likedByMe: Boolean(b.liked_by_me),
    commentsCount: b.comments_count ?? 0,
    comments: Array.isArray(b.comments) ? b.comments.map(mapBackendBlogComment) : [],
  };
}

export function mapBackendEditorial(ed) {
  if (!ed) return null;
  return {
    editorialId: ed.editorial_id,
    problemId: ed.problem_id,
    problemCode: ed.problem_code || "",
    problemTitle: ed.problem_title || "",
    authorId: ed.author_id,
    author: ed.author || "",
    authorRating: ed.author_rating ?? 0,
    title: ed.title || "",
    content: ed.content || "",
    timeComplexity: ed.time_complexity || "",
    spaceComplexity: ed.space_complexity || "",
    isPublished: ed.is_published ?? true,
    createdAt: ed.created_at || "",
    updatedAt: ed.updated_at || "",
  };
}

export function mapBackendSubmission(s) {
  if (!s) return null;
  const memoryMb =
    s.memory_used_kb != null ? Number((s.memory_used_kb / 1024).toFixed(1)) : s.memory;
  const totalTests = s.total_test_cases ?? 0;
  const passedCount = s.passed_test_cases ?? 0;

  return {
    id: s.submission_id != null ? String(s.submission_id) : s.id,
    submissionId: s.submission_id,
    userId: s.user_id ?? s.userId,
    username: s.username || "",
    problemId: s.problem_code || (s.problem_id != null ? String(s.problem_id) : s.problemId),
    problemTitle: s.problem_title ?? s.problemTitle ?? "",
    contestCode: s.contest_code ?? s.contestCode ?? null,
    language: s.language || "",
    code: s.source_code ?? s.code ?? "",
    verdict: s.verdict || "QUEUE",
    time: s.execution_time_ms ?? s.time ?? undefined,
    memory: memoryMb ?? undefined,
    passedTests: s.passedTests || (totalTests > 0 ? `${passedCount}/${totalTests}` : undefined),
    submittedAt: s.submitted_at ?? s.submittedAt ?? "",
    judgedAt: s.judged_at ?? s.judgedAt ?? null,
  };
}

function mapBackendProfile(data) {
  const user = data?.user;
  if (!user) return null;

  return {
    user: {
      id: String(user.user_id),
      userId: user.user_id,
      username: user.username,
      displayName: user.display_name || user.username,
      email: user.email,
      role: user.role || "User",
      avatar: user.avatar_url,
      country: user.country_code || "",
      university: user.university || "",
      bio: user.bio || "",
      rating: user.rating ?? 0,
      maxRating: user.max_rating ?? 0,
      rank: user.rank_title || getRankTitle(Number(user.rating) || 0),
      globalRank: user.global_rank ?? 0,
      problemsSolved: user.problems_solved ?? 0,
      contestsParticipated: user.contests_participated ?? 0,
      joinedDate: user.joined_date,
      lastLogin: user.last_login,
      isActive: user.is_active,
      contribution: user.contribution_score ?? 0,
      friends: user.friends || [],
      followers: user.followers || [],
      hideFriendsAdded: Boolean(user.hide_friends_added),
      hideWhoAddedMe: Boolean(user.hide_who_added_me),
    },
    ratingHistory: (data.rating_history || []).map((item) => ({
      contestId: item.contest_id,
      contestCode: item.contest_code,
      contestName: item.contest_name,
      date: item.date,
      oldRating: item.old_rating,
      newRating: item.new_rating,
      rank: item.rank,
      change: item.change,
    })),
    dailyActivity: (data.daily_activity || []).map((item) => ({
      date: item.date,
      count: item.count,
      acceptedCount: item.accepted_count,
      problemsSolved: item.problems_solved,
    })),
    solvedRatingDistribution: (data.solved_rating_distribution || []).map((item) => ({
      rating: item.rating,
      count: item.count,
    })),
    pastContests: (data.past_contests || []).map((item) => ({
      id: item.contest_id,
      code: item.contest_code,
      name: item.contest_name,
      type: item.contest_type,
      startTime: item.start_time,
      rank: item.rank ?? null,
      solvedCount: item.solved_count,
      totalProblems: item.total_problems,
      oldRating: item.old_rating ?? null,
      newRating: item.new_rating ?? null,
      ratingChange: item.rating_change ?? null,
    })),
    favorites: data.favorites || [],
    submissions: (data.submissions || []).map((item) => ({
      id: item.submission_id,
      userId: String(item.user_id),
      username: item.username,
      problemId: item.problem_code || String(item.problem_id),
      problemTitle: item.problem_title,
      language: item.language,
      verdict: item.verdict,
      time: item.execution_time_ms,
      memory: item.memory_used_kb,
      submittedAt: item.submitted_at,
      sourceCode: item.source_code,
    })),
  };
}

export const api = {
  async getProblems(filters = {}, options = {}) {
    const params = new URLSearchParams();

    if (filters.page) params.set("page", String(filters.page));
    if (filters.limit) params.set("limit", String(filters.limit));
    if (filters.search?.trim()) params.set("search", filters.search.trim());

    if (filters.difficulty && filters.difficulty !== "All") {
      params.set("difficulty", filters.difficulty);
    }

    const minRating = filters.minRating ?? filters.min_rating;
    const maxRating = filters.maxRating ?? filters.max_rating;
    if (minRating !== undefined && minRating !== null && minRating !== "") {
      params.set("min_rating", String(minRating));
    }
    if (maxRating !== undefined && maxRating !== null && maxRating !== "") {
      params.set("max_rating", String(maxRating));
    }

    const rawTags = Array.isArray(filters.tags)
      ? filters.tags
      : filters.tag && filters.tag !== "All"
        ? [filters.tag]
        : [];
    const cleanTags = rawTags.filter((t) => t && t !== "All");
    if (cleanTags.length > 0) {
      params.set("tags", cleanTags.join(","));
    }

    if (filters.division && filters.division !== "All") {
      params.set("division", filters.division);
    }

    const viewer = filters.user || filters.username;
    if (viewer) {
      params.set("user", viewer);
    }

    const solveFilter = filters.userStatus || filters.user_status || filters.status;
    if (
      solveFilter &&
      solveFilter !== "All" &&
      solveFilter !== "all" &&
      ["solved", "attempted", "unattempted", "unsolved"].includes(solveFilter)
    ) {
      params.set("user_status", solveFilter);
    }

    if (filters.sort) params.set("sort", filters.sort);
    if (filters.order) params.set("order", filters.order);

    const qs = params.toString();
    const data = await requestJSON(`/api/problems${qs ? `?${qs}` : ""}`, options);

    return {
      items: Array.isArray(data?.items) ? data.items.map(mapBackendProblem) : [],
      pagination: data?.pagination || { page: 1, limit: 20, total: 0, total_pages: 0 },
    };
  },

  async getProblem(id, userOrOptions) {
    const options =
      typeof userOrOptions === "string"
        ? { user: userOrOptions }
        : userOrOptions && typeof userOrOptions === "object"
          ? userOrOptions
          : {};
    const params = new URLSearchParams();
    if (options.user) params.set("user", options.user);
    const qs = params.toString();

    try {
      const data = await requestJSON(
        `/api/problems/${encodeURIComponent(id)}${qs ? `?${qs}` : ""}`,
        { signal: options.signal },
      );
      return data ? mapBackendProblem(data) : null;
    } catch (err) {
      if (err.status === 404) return null;
      throw err;
    }
  },

  async getTags(options = {}) {
    const data = await requestJSON("/api/tags", options);
    return Array.isArray(data?.items) ? data.items : [];
  },

  async getContests(filtersOrStatus, options = {}) {
    const filters =
      typeof filtersOrStatus === "string"
        ? { status: filtersOrStatus }
        : filtersOrStatus && typeof filtersOrStatus === "object"
          ? filtersOrStatus
          : {};
    const params = new URLSearchParams();
    if (filters.user || filters.username) {
      params.set("user", filters.user || filters.username);
    }
    if (filters.includeAll) {
      params.set("include_all", "true");
    }
    const qs = params.toString();
    const data = await requestJSON(`/api/contests${qs ? `?${qs}` : ""}`, options);
    const items = Array.isArray(data?.items) ? data.items.map(mapBackendContest) : [];
    return filters.status ? items.filter((c) => c.status === filters.status) : items;
  },

  async getContest(id, options = {}) {
    const opts =
      typeof options === "string"
        ? { user: options }
        : options && typeof options === "object"
          ? options
          : {};
    const params = new URLSearchParams();
    if (opts.user || opts.username) {
      params.set("user", opts.user || opts.username);
    }
    const qs = params.toString();

    try {
      const data = await requestJSON(
        `/api/contests/${encodeURIComponent(id)}${qs ? `?${qs}` : ""}`,
        { signal: opts.signal, token: opts.token },
      );
      if (!data?.contest) return null;
      return {
        ...mapBackendContest(data.contest),
        problems: Array.isArray(data.problems) ? data.problems.map(mapBackendContestProblem) : [],
        standings: Array.isArray(data.standings) ? data.standings.map(mapBackendStandingRow) : [],
        submissions: Array.isArray(data.submissions) ? data.submissions : [],
      };
    } catch (err) {
      if (err.status === 404) return null;
      throw err;
    }
  },

  async getContestStandings(id, options = {}) {
    try {
      const data = await requestJSON(`/api/contests/${encodeURIComponent(id)}/standings`, options);
      return {
        contestId: data?.contest_id,
        contestCode: data?.contest_code || "",
        contestName: data?.contest_name || "",
        scoringType: data?.scoring_type || "ICPC",
        isRated: Boolean(data?.is_rated),
        ratingsFinalized: Boolean(data?.ratings_finalized),
        status: data?.status || "",
        sequence: data?.sequence ?? 0,
        updatedAt: data?.updated_at || "",
        standings: Array.isArray(data?.standings) ? data.standings.map(mapBackendStandingRow) : [],
      };
    } catch (err) {
      if (err.status === 404) return null;
      throw err;
    }
  },

  async getContestParticipants(id, options = {}) {
    try {
      const data = await requestJSON(
        `/api/contests/${encodeURIComponent(id)}/participants`,
        options,
      );
      return Array.isArray(data?.items) ? data.items.map(mapBackendParticipant) : [];
    } catch (err) {
      if (err.status === 404) return null;
      throw err;
    }
  },

  async getContestRatings(id, options = {}) {
    try {
      const data = await requestJSON(`/api/contests/${encodeURIComponent(id)}/ratings`, options);
      return {
        contestId: data?.contest_id,
        contestCode: data?.contest_code || "",
        contestName: data?.contest_name || "",
        isRated: Boolean(data?.is_rated),
        ratingsFinalized: Boolean(data?.ratings_finalized),
        status: data?.status || "",
        updates: Array.isArray(data?.updates)
          ? data.updates.map(mapBackendContestRatingUpdate)
          : [],
      };
    } catch (err) {
      if (err.status === 404) return null;
      throw err;
    }
  },

  async finalizeContestRatings(id, options = {}) {
    const data = await requestJSON(`/api/contests/${encodeURIComponent(id)}/ratings`, {
      method: "POST",
      token: options.token,
      signal: options.signal,
    });
    return {
      contestId: data?.contest_id,
      contestCode: data?.contest_code || "",
      contestName: data?.contest_name || "",
      isRated: Boolean(data?.is_rated),
      ratingsFinalized: Boolean(data?.ratings_finalized),
      status: data?.status || "",
      updates: Array.isArray(data?.updates) ? data.updates.map(mapBackendContestRatingUpdate) : [],
    };
  },

  async getCourses(filters = {}) {
    await delay(150);
    let result = [...courses];
    if (filters.category && filters.category !== "All") {
      result = result.filter((c) => c.category === filters.category);
    }
    if (filters.difficulty && filters.difficulty !== "All") {
      result = result.filter(
        (c) => c.difficulty.toLowerCase() === filters.difficulty.toLowerCase(),
      );
    }
    if (filters.search) {
      const q = filters.search.toLowerCase();
      result = result.filter((c) => c.title.toLowerCase().includes(q));
    }
    return result;
  },

  async getCourse(id) {
    await delay(120);
    return courses.find((c) => c.id === id) || null;
  },

  async getLesson(courseId, lessonId) {
    await delay(100);
    return (
      lessons.find((l) => l.id === lessonId && l.courseId === courseId) ||
      lessons.find((l) => l.id === lessonId) ||
      null
    );
  },

  async getAssignments() {
    await delay(150);
    return assignments;
  },

  async getAssignment(id) {
    await delay(100);
    return assignments.find((a) => a.id === id) || null;
  },

  async getProfile(username, options = {}) {
    const endpoint = username ? `/api/users/${encodeURIComponent(username)}` : "/api/profile";
    const data = await requestJSON(endpoint, options);
    return mapBackendProfile(data);
  },

  async updateProfile(usernameOrData, maybeData, options = {}) {
    const hasUsername = typeof usernameOrData === "string";
    const username = hasUsername ? usernameOrData : "";
    const payloadInput = hasUsername ? maybeData || {} : usernameOrData || {};
    const reqOptions = hasUsername ? options : maybeData || {};

    const body = {};
    if (payloadInput.username !== undefined) body.username = payloadInput.username;
    if (payloadInput.email !== undefined) body.email = payloadInput.email;
    if (payloadInput.displayName !== undefined || payloadInput.display_name !== undefined) {
      body.display_name = payloadInput.displayName ?? payloadInput.display_name;
    }
    if (payloadInput.bio !== undefined) body.bio = payloadInput.bio;
    if (payloadInput.avatar !== undefined || payloadInput.avatar_url !== undefined) {
      body.avatar_url = payloadInput.avatar ?? payloadInput.avatar_url;
    }
    if (payloadInput.countryCode !== undefined || payloadInput.country_code !== undefined) {
      body.country_code = payloadInput.countryCode ?? payloadInput.country_code;
    }
    if (payloadInput.university !== undefined) body.university = payloadInput.university;
    if (
      payloadInput.hideFriendsAdded !== undefined ||
      payloadInput.hide_friends_added !== undefined
    ) {
      body.hide_friends_added = payloadInput.hideFriendsAdded ?? payloadInput.hide_friends_added;
    }
    if (payloadInput.hideWhoAddedMe !== undefined || payloadInput.hide_who_added_me !== undefined) {
      body.hide_who_added_me = payloadInput.hideWhoAddedMe ?? payloadInput.hide_who_added_me;
    }

    const endpoint = username
      ? `/api/users/${encodeURIComponent(username)}/profile`
      : "/api/profile";
    const data = await requestJSON(endpoint, {
      ...reqOptions,
      method: "PUT",
      body,
    });
    return mapBackendProfile(data);
  },

  async getFriends(options = {}) {
    return requestJSON("/api/friends", options);
  },

  async getUserFriends(username, options = {}) {
    return requestJSON(`/api/users/${encodeURIComponent(username)}/friends`, options);
  },

  async getFriendRequests(options = {}) {
    return requestJSON("/api/friends/requests", options);
  },

  async sendFriendRequest(targetUsername, options = {}) {
    return requestJSON("/api/friends/requests", {
      ...options,
      method: "POST",
      body: { target_username: targetUsername },
    });
  },

  async acceptFriendRequest(requesterUsername, options = {}) {
    return requestJSON(`/api/friends/requests/${encodeURIComponent(requesterUsername)}/accept`, {
      ...options,
      method: "POST",
    });
  },

  async rejectFriendRequest(requesterUsername, options = {}) {
    return requestJSON(`/api/friends/requests/${encodeURIComponent(requesterUsername)}/reject`, {
      ...options,
      method: "POST",
    });
  },

  async cancelFriendRequest(targetUsername, options = {}) {
    return requestJSON(`/api/friends/requests/${encodeURIComponent(targetUsername)}`, {
      ...options,
      method: "DELETE",
    });
  },

  async removeFriend(username, options = {}) {
    return requestJSON(`/api/friends/${encodeURIComponent(username)}`, {
      ...options,
      method: "DELETE",
    });
  },

  async getDashboardStats(options = {}) {
    return requestJSON("/api/dashboard/stats", options);
  },

  async getRankings(filters = {}, options = {}) {
    const params = new URLSearchParams();

    if (filters.page) params.set("page", String(filters.page));
    if (filters.limit) params.set("limit", String(filters.limit));
    if (filters.search?.trim()) params.set("search", filters.search.trim());
    if (filters.country && filters.country !== "All") {
      params.set("country", filters.country);
    }

    const minRating = filters.minRating ?? filters.min_rating;
    const maxRating = filters.maxRating ?? filters.max_rating;
    if (minRating !== undefined && minRating !== null && minRating !== "") {
      params.set("min_rating", String(minRating));
    }
    if (maxRating !== undefined && maxRating !== null && maxRating !== "") {
      params.set("max_rating", String(maxRating));
    }

    const rankTier = filters.rankTier ?? filters.rank_tier;
    if (rankTier && rankTier !== "All") {
      params.set("rank_tier", rankTier);
    }

    if (filters.sort) params.set("sort", filters.sort);
    if (filters.order) params.set("order", filters.order);
    if (filters.includeInactive) params.set("include_inactive", "true");

    const qs = params.toString();
    const data = await requestJSON(`/api/leaderboard${qs ? `?${qs}` : ""}`, options);

    return {
      items: Array.isArray(data?.items) ? data.items.map(mapBackendLeaderboardUser) : [],
      pagination: data?.pagination || { page: 1, limit: 20, total: 0, total_pages: 0 },
    };
  },

  async getUserRatingHistory(username, options = {}) {
    try {
      const data = await requestJSON(
        `/api/users/${encodeURIComponent(username)}/rating-history`,
        options,
      );
      return {
        userId: data.user_id,
        username: data.username,
        displayName: data.display_name || data.username,
        country: data.country_code || "",
        rating: data.rating ?? 0,
        maxRating: data.max_rating ?? 0,
        rankTitle: data.rank_title || "",
        maxRankTitle: data.max_rank_title || "",
        globalRank: data.global_rank ?? 0,
        lastRatingChange: data.last_rating_change ?? null,
        contestsParticipated: data.contests_participated ?? 0,
        ratingHistory: Array.isArray(data.rating_history)
          ? data.rating_history.map((item) => ({
              contestId: item.contest_id,
              contestCode: item.contest_code,
              contestName: item.contest_name,
              date: item.date,
              oldRating: item.old_rating,
              newRating: item.new_rating,
              change: item.change,
              rank: item.rank,
            }))
          : [],
      };
    } catch (err) {
      if (err.status === 404) return null;
      throw err;
    }
  },

  async getSubmissions(filtersOrUserId, options = {}) {
    const params = new URLSearchParams();
    if (typeof filtersOrUserId === "string" && filtersOrUserId) {
      params.set("username", filtersOrUserId);
    } else if (filtersOrUserId && typeof filtersOrUserId === "object") {
      if (filtersOrUserId.username) params.set("username", filtersOrUserId.username);
      if (filtersOrUserId.problem) params.set("problem", filtersOrUserId.problem);
      if (filtersOrUserId.contest) params.set("contest", filtersOrUserId.contest);
    }
    const qs = params.toString();
    const data = await requestJSON(`/api/submissions${qs ? `?${qs}` : ""}`, options);
    const items = Array.isArray(data?.items) ? data.items : Array.isArray(data) ? data : [];
    return items.map(mapBackendSubmission);
  },

  async submitCode(data, options = {}) {
    const payload = {
      username: data.username,
      problem_code: data.problemCode || data.problem_code,
      language: data.language,
      source_code: data.sourceCode || data.source_code,
    };
    const contestCode = data.contestCode || data.contest_code;
    if (contestCode) {
      payload.contest_code = contestCode;
    }
    const created = await requestJSON("/api/submissions", {
      ...options,
      method: "POST",
      body: JSON.stringify(payload),
    });
    return mapBackendSubmission(created);
  },

  async enrollCourse(courseId) {
    await delay(200);
    return { success: true, courseId, message: "Enrolled successfully" };
  },

  async registerContest(contestId, options = {}) {
    return requestJSON(`/api/contests/${encodeURIComponent(contestId)}/register`, {
      method: "POST",
      token: options.token,
      signal: options.signal,
    });
  },

  async unregisterContest(contestId, options = {}) {
    return requestJSON(`/api/contests/${encodeURIComponent(contestId)}/register`, {
      method: "DELETE",
      token: options.token,
      signal: options.signal,
    });
  },

  async getWebSocketTicket(options = {}) {
    return requestJSON("/api/ws/ticket", {
      method: "POST",
      token: options.token,
      signal: options.signal,
    });
  },

  async register({ username, email, password, displayName }, options = {}) {
    const payload = {
      username: username.trim(),
      email: email.trim(),
      password,
    };
    if (displayName && displayName.trim()) {
      payload.display_name = displayName.trim();
    }
    const data = await requestJSON("/api/auth/register", {
      method: "POST",
      body: payload,
      token: "",
      signal: options.signal,
    });
    return {
      user: mapBackendAuthUser(data?.user),
    };
  },

  async login({ email, password }, options = {}) {
    const data = await requestJSON("/api/auth/login", {
      method: "POST",
      body: {
        email: email.trim(),
        password,
      },
      token: "",
      signal: options.signal,
    });
    return {
      token: data?.token || "",
      user: mapBackendAuthUser(data?.user),
    };
  },

  async getCurrentUser(options = {}) {
    const data = await requestJSON("/api/auth/me", {
      method: "GET",
      token: options.token,
      signal: options.signal,
    });
    return mapBackendAuthUser(data?.user);
  },

  async resendVerification(email, options = {}) {
    return requestJSON("/api/auth/resend-verification", {
      method: "POST",
      body: { email: email.trim() },
      token: "",
      signal: options.signal,
    });
  },

  async getBlogs(filters = {}, options = {}) {
    const params = new URLSearchParams();
    if (filters.page) params.set("page", String(filters.page));
    if (filters.limit) params.set("limit", String(filters.limit));
    if (filters.category && filters.category !== "ALL" && filters.category !== "All") {
      params.set("category", filters.category);
    }
    if (filters.status) params.set("status", filters.status);
    if (filters.search?.trim()) params.set("search", filters.search.trim());
    if (filters.author?.trim()) params.set("author", filters.author.trim());
    const qs = params.toString();
    const data = await requestJSON(`/api/blogs${qs ? `?${qs}` : ""}`, options);
    return {
      items: Array.isArray(data?.items) ? data.items.map(mapBackendBlog) : [],
      pagination: data?.pagination || { page: 1, limit: 20, total: 0, total_pages: 0 },
    };
  },

  async getBlog(id, options = {}) {
    try {
      const data = await requestJSON(`/api/blogs/${encodeURIComponent(id)}`, options);
      return data ? mapBackendBlog(data) : null;
    } catch (err) {
      if (err.status === 404) return null;
      throw err;
    }
  },

  async createBlog(data, options = {}) {
    const payload = {
      title: data.title,
      category: data.category,
      summary: data.summary || "",
      content: data.content,
      tags: Array.isArray(data.tags) ? data.tags : [],
    };
    if (data.contestId !== undefined && data.contestId !== null) {
      payload.contest_id = data.contestId;
    }
    if (data.status) {
      payload.status = data.status;
    }
    const created = await requestJSON("/api/blogs", {
      ...options,
      method: "POST",
      body: payload,
    });
    return mapBackendBlog(created);
  },

  async updateBlog(id, data, options = {}) {
    const payload = {};
    if (data.title !== undefined) payload.title = data.title;
    if (data.category !== undefined) payload.category = data.category;
    if (data.summary !== undefined) payload.summary = data.summary;
    if (data.content !== undefined) payload.content = data.content;
    if (data.tags !== undefined) payload.tags = data.tags;
    if (data.status !== undefined) payload.status = data.status;
    const updated = await requestJSON(`/api/blogs/${encodeURIComponent(id)}`, {
      ...options,
      method: "PUT",
      body: payload,
    });
    return mapBackendBlog(updated);
  },

  async updateBlogStatus(id, status, options = {}) {
    return requestJSON(`/api/blogs/${encodeURIComponent(id)}/status`, {
      ...options,
      method: "PATCH",
      body: { status },
    });
  },

  async deleteBlog(id, options = {}) {
    return requestJSON(`/api/blogs/${encodeURIComponent(id)}`, {
      ...options,
      method: "DELETE",
    });
  },

  async getBlogComments(blogId, params = {}, options = {}) {
    const qsParams = new URLSearchParams();
    if (params.page) qsParams.set("page", String(params.page));
    if (params.limit) qsParams.set("limit", String(params.limit));
    const qs = qsParams.toString();
    const data = await requestJSON(
      `/api/blogs/${encodeURIComponent(blogId)}/comments${qs ? `?${qs}` : ""}`,
      options,
    );
    return {
      items: Array.isArray(data?.items) ? data.items.map(mapBackendBlogComment) : [],
      pagination: data?.pagination || { page: 1, limit: 20, total: 0, total_pages: 0 },
    };
  },

  async createBlogComment(blogId, content, options = {}) {
    const created = await requestJSON(`/api/blogs/${encodeURIComponent(blogId)}/comments`, {
      ...options,
      method: "POST",
      body: { content },
    });
    return mapBackendBlogComment(created);
  },

  async deleteBlogComment(blogId, commentId, options = {}) {
    return requestJSON(
      `/api/blogs/${encodeURIComponent(blogId)}/comments/${encodeURIComponent(commentId)}`,
      {
        ...options,
        method: "DELETE",
      },
    );
  },

  async toggleBlogLike(blogId, options = {}) {
    const data = await requestJSON(`/api/blogs/${encodeURIComponent(blogId)}/like`, {
      ...options,
      method: "POST",
    });
    return {
      blogId: data?.blog_id ?? blogId,
      likesCount: data?.likes_count ?? 0,
      liked: Boolean(data?.liked),
    };
  },

  async toggleCommentLike(blogId, commentId, options = {}) {
    const data = await requestJSON(
      `/api/blogs/${encodeURIComponent(blogId)}/comments/${encodeURIComponent(commentId)}/like`,
      {
        ...options,
        method: "POST",
      },
    );
    return {
      commentId: data?.comment_id ?? commentId,
      blogId: data?.blog_id ?? blogId,
      upvotesCount: data?.upvotes_count ?? 0,
      liked: Boolean(data?.liked),
    };
  },

  async getProblemEditorial(problemIdOrCode, options = {}) {
    try {
      const data = await requestJSON(
        `/api/problems/${encodeURIComponent(problemIdOrCode)}/editorial`,
        options,
      );
      return mapBackendEditorial(data);
    } catch (err) {
      if (err.status === 404) return null;
      throw err;
    }
  },

  async upsertProblemEditorial(problemIdOrCode, data, options = {}) {
    const saved = await requestJSON(
      `/api/problems/${encodeURIComponent(problemIdOrCode)}/editorial`,
      {
        ...options,
        method: "PUT",
        body: {
          title: data.title,
          content: data.content,
          time_complexity: data.timeComplexity ?? data.time_complexity ?? null,
          space_complexity: data.spaceComplexity ?? data.space_complexity ?? null,
          is_published: data.isPublished ?? data.is_published ?? true,
        },
      },
    );
    return mapBackendEditorial(saved);
  },

  async deleteProblemEditorial(problemIdOrCode, options = {}) {
    return requestJSON(`/api/problems/${encodeURIComponent(problemIdOrCode)}/editorial`, {
      ...options,
      method: "DELETE",
    });
  },
};

export default api;
