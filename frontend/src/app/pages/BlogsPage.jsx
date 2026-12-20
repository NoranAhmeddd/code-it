import React, { useCallback, useEffect, useState } from "react";
import { useParams, useNavigate, Link } from "@/app/router-compat";
import api from "../services/api";
import { useApp } from "../context/AppContext";
import { formatDate, getRatingColor } from "../utils/helpers";
import {
  BookOpen,
  MessageSquare,
  ArrowRight,
  ArrowLeft,
  PenSquare,
  Send,
  CheckCircle,
  ThumbsUp,
  Search,
  Trash2,
  Edit3,
  AlertCircle,
  Loader2,
} from "lucide-react";

export default function BlogsPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { currentUser, userRole } = useApp();
  const isAdmin = userRole === "admin" || String(currentUser?.role || "").toLowerCase() === "admin";

  // List state
  const [blogs, setBlogs] = useState([]);
  const [blogsPagination, setBlogsPagination] = useState({ page: 1, limit: 20, total: 0, total_pages: 0 });
  const [blogsPage, setBlogsPage] = useState(1);
  const [listLoading, setListLoading] = useState(true);
  const [listError, setListError] = useState("");
  const [categoryFilter, setCategoryFilter] = useState("ALL");
  const [searchQuery, setSearchQuery] = useState("");

  // Detail & comments state
  const [selectedBlog, setSelectedBlog] = useState(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState("");
  const [comments, setComments] = useState([]);
  const [commentsPagination, setCommentsPagination] = useState({ page: 1, limit: 20, total: 0, total_pages: 0 });
  const [commentsPage, setCommentsPage] = useState(1);
  const [newCommentText, setNewCommentText] = useState("");
  const [commentBusy, setCommentBusy] = useState(false);
  const [actionError, setActionError] = useState("");

  // Create / Edit blog modal state
  const [showSubmitModal, setShowSubmitModal] = useState(false);
  const [editingBlogId, setEditingBlogId] = useState(null);
  const [submitBusy, setSubmitBusy] = useState(false);
  const [submitSuccess, setSubmitSuccess] = useState(false);
  const [modalError, setModalError] = useState("");
  const [newTitle, setNewTitle] = useState("");
  const [newCategory, setNewCategory] = useState("Editorials");
  const [newSummary, setNewSummary] = useState("");
  const [newContent, setNewContent] = useState("");
  const [newTags, setNewTags] = useState("editorial, solutions");

  const loadBlogs = useCallback(
    async (signal) => {
      setListLoading(true);
      setListError("");
      try {
        const res = await api.getBlogs(
          {
            page: blogsPage,
            limit: 10,
            category: categoryFilter,
            search: searchQuery,
          },
          { signal },
        );
        setBlogs(res.items);
        setBlogsPagination(res.pagination);
      } catch (err) {
        if (err.name === "AbortError" || signal?.aborted) return;
        setListError(err.message || "Failed to load blogs.");
      } finally {
        if (!signal?.aborted) {
          setListLoading(false);
        }
      }
    },
    [blogsPage, categoryFilter, searchQuery],
  );

  const loadBlogDetail = useCallback(
    async (blogId, pageNum, signal) => {
      setDetailLoading(true);
      setDetailError("");
      try {
        const [blog, commentsRes] = await Promise.all([
          api.getBlog(blogId, { signal }),
          api.getBlogComments(blogId, { page: pageNum, limit: 20 }, { signal }),
        ]);
        if (!blog) {
          setSelectedBlog(null);
          setComments([]);
          setDetailError("Blog not found.");
          return;
        }
        setSelectedBlog(blog);
        setComments(commentsRes.items);
        setCommentsPagination(commentsRes.pagination);
      } catch (err) {
        if (err.name === "AbortError" || signal?.aborted) return;
        setDetailError(err.message || "Failed to load blog post.");
      } finally {
        if (!signal?.aborted) {
          setDetailLoading(false);
        }
      }
    },
    [],
  );

  useEffect(() => {
    const controller = new AbortController();
    if (id) {
      loadBlogDetail(id, commentsPage, controller.signal);
    } else {
      setSelectedBlog(null);
      loadBlogs(controller.signal);
    }
    return () => controller.abort();
  }, [id, commentsPage, loadBlogs, loadBlogDetail]);

  const openCreateModal = () => {
    setEditingBlogId(null);
    setNewTitle("");
    setNewCategory("Editorials");
    setNewSummary("");
    setNewContent("");
    setNewTags("editorial, solutions");
    setModalError("");
    setSubmitSuccess(false);
    setShowSubmitModal(true);
  };

  const openEditModal = (blog) => {
    setEditingBlogId(blog.id);
    setNewTitle(blog.title || "");
    setNewCategory(blog.category || "Editorials");
    setNewSummary(blog.summary || "");
    setNewContent(blog.content || "");
    setNewTags((blog.tags || []).join(", "));
    setModalError("");
    setSubmitSuccess(false);
    setShowSubmitModal(true);
  };

  const handlePostBlog = async (e) => {
    e.preventDefault();
    setModalError("");
    if (newTitle.trim().length < 3) {
      setModalError("Title must be at least 3 characters.");
      return;
    }
    if (newContent.trim().length < 10) {
      setModalError("Content must be at least 10 characters.");
      return;
    }

    const tags = newTags
      .split(",")
      .map((t) => t.trim())
      .filter(Boolean);

    setSubmitBusy(true);
    try {
      if (editingBlogId) {
        const updated = await api.updateBlog(editingBlogId, {
          title: newTitle.trim(),
          category: newCategory,
          summary: newSummary.trim(),
          content: newContent.trim(),
          tags,
        });
        setSelectedBlog(updated);
        setShowSubmitModal(false);
        if (!id) {
          await loadBlogs();
        }
      } else {
        await api.createBlog({
          title: newTitle.trim(),
          category: newCategory,
          summary: newSummary.trim(),
          content: newContent.trim(),
          tags,
        });
        setSubmitSuccess(true);
        await loadBlogs();
        setTimeout(() => {
          setSubmitSuccess(false);
          setShowSubmitModal(false);
        }, 1200);
      }
    } catch (err) {
      setModalError(err.message || "Failed to save blog post.");
    } finally {
      setSubmitBusy(false);
    }
  };

  const handleDeleteBlog = async (blogId) => {
    setActionError("");
    try {
      await api.deleteBlog(blogId);
      if (id) {
        navigate("/blogs");
      } else {
        await loadBlogs();
      }
    } catch (err) {
      setActionError(err.message || "Failed to delete blog post.");
    }
  };

  const handleAddComment = async (e) => {
    e.preventDefault();
    if (!newCommentText.trim() || !selectedBlog) return;
    setActionError("");
    setCommentBusy(true);
    try {
      await api.createBlogComment(selectedBlog.id, newCommentText.trim());
      setNewCommentText("");
      setCommentsPage(1);
      await loadBlogDetail(selectedBlog.id, 1);
    } catch (err) {
      setActionError(err.message || "Failed to post comment.");
    } finally {
      setCommentBusy(false);
    }
  };

  const handleDeleteComment = async (commentId) => {
    if (!selectedBlog) return;
    setActionError("");
    try {
      await api.deleteBlogComment(selectedBlog.id, commentId);
      await loadBlogDetail(selectedBlog.id, commentsPage);
    } catch (err) {
      setActionError(err.message || "Failed to delete comment.");
    }
  };

  const handleToggleBlogLike = async (blogId) => {
    setActionError("");
    setListError("");
    try {
      const res = await api.toggleBlogLike(blogId);
      setBlogs((prev) =>
        prev.map((b) =>
          b.id === String(blogId) || b.blogId === Number(blogId)
            ? { ...b, likesCount: res.likesCount, likedByMe: res.liked }
            : b,
        ),
      );
      setSelectedBlog((prev) =>
        prev && (prev.id === String(blogId) || prev.blogId === Number(blogId))
          ? { ...prev, likesCount: res.likesCount, likedByMe: res.liked }
          : prev,
      );
    } catch (err) {
      const msg = err.message || "Failed to update blog like.";
      if (selectedBlog) setActionError(msg);
      else setListError(msg);
    }
  };

  const handleToggleCommentLike = async (commentId) => {
    if (!selectedBlog) return;
    setActionError("");
    try {
      const res = await api.toggleCommentLike(selectedBlog.id, commentId);
      setComments((prev) =>
        prev.map((c) =>
          c.id === String(commentId) || c.commentId === Number(commentId)
            ? { ...c, upvotes: res.upvotesCount, likedByMe: res.liked }
            : c,
        ),
      );
    } catch (err) {
      setActionError(err.message || "Failed to update comment like.");
    }
  };

  const canManageBlog = (blog) =>
    Boolean(blog && (isAdmin || (currentUser?.username && blog.author === currentUser.username)));

  const canManageComment = (comment) =>
    Boolean(
      comment && (isAdmin || (currentUser?.username && comment.author === currentUser.username)),
    );

  return (
    <div className="max-w-6xl mx-auto px-4 py-8 space-y-6">
      {/* Top Banner / Breadcrumb */}
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 border-b border-slate-800 pb-4">
        <div>
          <div className="flex items-center space-x-2 text-xs font-mono text-blue-400 font-semibold uppercase">
            <BookOpen size={14} />
            <span>Community Blogs &amp; Editorials</span>
          </div>
          <h1 className="text-2xl font-black text-white tracking-tight mt-0.5">
            {selectedBlog ? selectedBlog.title : "Competitive Arena Blogs"}
          </h1>
          <p className="text-xs text-slate-400">
            Official contest editorials, advanced algorithmic analyses, tutorials, and
            announcements.
          </p>
        </div>

        <div className="flex items-center space-x-3">
          {id ? (
            <button
              onClick={() => navigate("/blogs")}
              className="px-3.5 py-1.5 bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-semibold rounded-lg flex items-center space-x-1.5 transition"
            >
              <ArrowLeft size={14} />
              <span>Back to All Blogs</span>
            </button>
          ) : (
            <button
              onClick={openCreateModal}
              className="px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-xs font-bold rounded-lg flex items-center space-x-1.5 shadow-md shadow-blue-500/20 transition"
            >
              <PenSquare size={14} />
              <span>Write Blog Post</span>
            </button>
          )}
        </div>
      </div>

      {actionError && (
        <div className="flex items-center justify-between gap-3 p-3.5 rounded-xl border border-rose-500/30 bg-rose-950/40 text-xs text-rose-300">
          <div className="flex items-center gap-2">
            <AlertCircle size={15} className="shrink-0" />
            <span>{actionError}</span>
          </div>
          <button
            onClick={() => setActionError("")}
            className="text-rose-200 hover:underline font-semibold shrink-0"
          >
            Dismiss
          </button>
        </div>
      )}

      {/* DETAIL VIEW */}
      {id ? (
        detailLoading ? (
          <div className="cp-card p-10 flex items-center justify-center gap-3 text-xs text-slate-400">
            <Loader2 size={16} className="animate-spin text-blue-400" />
            <span>Loading blog post...</span>
          </div>
        ) : detailError || !selectedBlog ? (
          <div className="cp-card p-8 text-center space-y-3">
            <p className="text-sm text-rose-400 font-semibold">{detailError || "Blog not found."}</p>
            <button
              onClick={() => navigate("/blogs")}
              className="px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-xs font-semibold rounded-lg transition"
            >
              Back to Blogs
            </button>
          </div>
        ) : (
          <div className="space-y-6">
            <div className="cp-card p-6 md:p-8 space-y-6">
              {/* Meta header */}
              <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-800 pb-4 text-xs">
                <div className="flex items-center space-x-3">
                  <Link
                    to={`/profile/${selectedBlog.author}`}
                    className="w-10 h-10 rounded-xl bg-slate-800 border border-slate-700 overflow-hidden flex items-center justify-center font-bold text-white shrink-0"
                  >
                    {selectedBlog.authorAvatar ? (
                      <img
                        src={selectedBlog.authorAvatar}
                        alt="avatar"
                        className="w-full h-full object-cover"
                      />
                    ) : (
                      <span>{(selectedBlog.author || "U").slice(0, 1).toUpperCase()}</span>
                    )}
                  </Link>

                  <div>
                    <div className="flex items-center space-x-2">
                      <Link
                        to={`/profile/${selectedBlog.author}`}
                        className={`font-bold hover:underline ${getRatingColor(selectedBlog.authorRating)}`}
                      >
                        {selectedBlog.author}
                      </Link>
                      <span className="px-2 py-0.5 rounded bg-blue-500/10 text-blue-400 border border-blue-500/20 text-[10px] font-mono uppercase">
                        {selectedBlog.category}
                      </span>
                      {selectedBlog.status === "pending" && (
                        <span className="px-2 py-0.5 rounded bg-amber-500/15 text-amber-400 border border-amber-500/30 text-[10px] font-mono">
                          Pending Admin Review
                        </span>
                      )}
                    </div>
                    <div className="text-slate-500 text-[11px] font-mono mt-0.5">
                      Published: {formatDate(selectedBlog.date)}
                    </div>
                  </div>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  {(selectedBlog.tags || []).map((t) => (
                    <span
                      key={t}
                      className="px-2 py-0.5 rounded bg-slate-800 text-slate-300 text-[11px] font-mono border border-slate-700/60"
                    >
                      #{t}
                    </span>
                  ))}
                  {canManageBlog(selectedBlog) && (
                    <div className="flex items-center gap-1.5 ml-2">
                      <button
                        onClick={() => openEditModal(selectedBlog)}
                        className="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700 text-slate-200 inline-flex items-center gap-1"
                      >
                        <Edit3 size={12} />
                        <span>Edit</span>
                      </button>
                      <button
                        onClick={() => handleDeleteBlog(selectedBlog.id)}
                        className="px-2.5 py-1 rounded bg-rose-950/60 hover:bg-rose-900/60 text-rose-300 border border-rose-500/30 inline-flex items-center gap-1"
                      >
                        <Trash2 size={12} />
                        <span>Delete</span>
                      </button>
                    </div>
                  )}
                </div>
              </div>

              {/* Blog Full Content */}
              <div className="prose prose-invert max-w-none text-slate-200 text-sm leading-relaxed space-y-4 whitespace-pre-line">
                {selectedBlog.content || selectedBlog.summary}
              </div>

              <div className="pt-4 border-t border-slate-800/80 flex items-center justify-between text-xs">
                <button
                  type="button"
                  onClick={() => handleToggleBlogLike(selectedBlog.id)}
                  aria-label={selectedBlog.likedByMe ? "Unlike blog" : "Like blog"}
                  className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border font-semibold transition ${
                    selectedBlog.likedByMe
                      ? "bg-blue-600/20 text-blue-300 border-blue-500/40 hover:bg-blue-600/30"
                      : "bg-slate-900 text-slate-300 border-slate-700 hover:text-white hover:border-slate-600"
                  }`}
                >
                  <ThumbsUp size={13} />
                  <span>{selectedBlog.likedByMe ? "Liked" : "Like"}</span>
                  <span className="font-mono text-[11px] opacity-80">
                    ({selectedBlog.likesCount ?? 0})
                  </span>
                </button>
              </div>
            </div>

            {/* Comments Section */}
            <div className="cp-card p-6 md:p-8 space-y-6">
              <div className="flex items-center justify-between border-b border-slate-800 pb-3">
                <h2 className="text-base font-bold text-white flex items-center space-x-2">
                  <MessageSquare size={16} className="text-blue-400" />
                  <span>
                    Discussion &amp; Comments ({commentsPagination.total ?? comments.length})
                  </span>
                </h2>
              </div>

              {/* Comment Form */}
              <form onSubmit={handleAddComment} className="space-y-3">
                <textarea
                  rows={3}
                  placeholder="Share your thoughts, solution doubts, or optimizations..."
                  value={newCommentText}
                  onChange={(e) => setNewCommentText(e.target.value)}
                  className="w-full bg-slate-950 border border-slate-700 rounded-xl p-3.5 text-xs text-white placeholder-slate-500 focus:outline-none focus:border-blue-500"
                />
                <div className="flex justify-end">
                  <button
                    type="submit"
                    disabled={!newCommentText.trim() || commentBusy}
                    className="px-4 py-2 bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white rounded-lg text-xs font-bold flex items-center space-x-1.5 transition"
                  >
                    <Send size={13} />
                    <span>{commentBusy ? "Posting..." : "Post Comment"}</span>
                  </button>
                </div>
              </form>

              {/* Comments List */}
              <div className="space-y-3 pt-2">
                {comments.length === 0 ? (
                  <div className="text-center py-6 text-slate-500 text-xs">
                    No comments yet. Start the conversation!
                  </div>
                ) : (
                  comments.map((c) => (
                    <div
                      key={c.id}
                      className="p-4 bg-slate-950/60 border border-slate-800 rounded-xl space-y-2 text-xs"
                    >
                      <div className="flex items-center justify-between">
                        <div className="flex items-center space-x-2">
                          <Link
                            to={`/profile/${c.author}`}
                            className={`font-bold hover:underline ${getRatingColor(c.authorRating)}`}
                          >
                            {c.author}
                          </Link>
                          <span className="text-slate-600">•</span>
                          <span className="text-slate-500 font-mono text-[11px]">
                            {formatDate(c.date)}
                          </span>
                        </div>
                        <div className="flex items-center gap-3">
                          <button
                            type="button"
                            onClick={() => handleToggleCommentLike(c.id)}
                            aria-label={c.likedByMe ? "Unlike comment" : "Like comment"}
                            className={`text-[11px] inline-flex items-center space-x-1 px-2 py-0.5 rounded border transition ${
                              c.likedByMe
                                ? "bg-blue-600/20 text-blue-300 border-blue-500/40"
                                : "bg-slate-900/70 text-slate-400 border-slate-800 hover:text-slate-200"
                            }`}
                          >
                            <ThumbsUp size={11} />
                            <span>{c.upvotes || 0}</span>
                          </button>
                          {canManageComment(c) && (
                            <button
                              type="button"
                              onClick={() => handleDeleteComment(c.id)}
                              className="text-rose-400 hover:text-rose-300 inline-flex items-center gap-1 text-[11px]"
                              title="Delete comment"
                            >
                              <Trash2 size={11} />
                              <span>Delete</span>
                            </button>
                          )}
                        </div>
                      </div>
                      <p className="text-slate-300 leading-relaxed">{c.text}</p>
                    </div>
                  ))
                )}
              </div>

              {commentsPagination.total_pages > 1 && (
                <div className="flex items-center justify-between pt-2 text-xs text-slate-400">
                  <span>
                    Page {commentsPagination.page} of {commentsPagination.total_pages}
                  </span>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      disabled={commentsPage <= 1}
                      onClick={() => setCommentsPage((p) => Math.max(1, p - 1))}
                      className="px-3 py-1 rounded bg-slate-800 hover:bg-slate-700 disabled:opacity-40 text-slate-200"
                    >
                      Previous
                    </button>
                    <button
                      type="button"
                      disabled={commentsPage >= commentsPagination.total_pages}
                      onClick={() => setCommentsPage((p) => p + 1)}
                      className="px-3 py-1 rounded bg-slate-800 hover:bg-slate-700 disabled:opacity-40 text-slate-200"
                    >
                      Next
                    </button>
                  </div>
                </div>
              )}
            </div>
          </div>
        )
      ) : (
        /* LIST VIEW */
        <div className="space-y-6">
          {/* Filter Bar */}
          <div className="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3 bg-slate-900/60 border border-slate-800 p-3 rounded-xl text-xs">
            <div className="flex items-center space-x-1 font-mono overflow-x-auto pb-1 sm:pb-0">
              {["ALL", "Editorials", "Announcements", "Tutorials", "Platform", "Community"].map(
                (cat) => (
                  <button
                    key={cat}
                    onClick={() => {
                      setCategoryFilter(cat);
                      setBlogsPage(1);
                    }}
                    className={`px-3 py-1.5 rounded-lg transition whitespace-nowrap ${
                      categoryFilter === cat
                        ? "bg-blue-600 text-white font-bold"
                        : "text-slate-400 hover:text-white hover:bg-slate-800"
                    }`}
                  >
                    {cat}
                  </button>
                ),
              )}
            </div>

            <div className="relative">
              <Search size={14} className="absolute left-3 top-2.5 text-slate-500" />
              <input
                type="text"
                placeholder="Search blogs..."
                value={searchQuery}
                onChange={(e) => {
                  setSearchQuery(e.target.value);
                  setBlogsPage(1);
                }}
                className="bg-slate-950 border border-slate-700/80 rounded-lg pl-9 pr-3 py-1.5 text-xs text-white placeholder-slate-500 focus:outline-none focus:border-blue-500 w-full sm:w-60"
              />
            </div>
          </div>

          {listLoading ? (
            <div className="cp-card p-10 flex items-center justify-center gap-3 text-xs text-slate-400">
              <Loader2 size={16} className="animate-spin text-blue-400" />
              <span>Loading blogs...</span>
            </div>
          ) : listError ? (
            <div className="cp-card p-8 text-center space-y-3">
              <p className="text-sm text-rose-400 font-semibold">{listError}</p>
              <button
                onClick={() => loadBlogs()}
                className="px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-xs font-semibold rounded-lg transition"
              >
                Retry
              </button>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-4">
              {blogs.length === 0 ? (
                <div className="p-12 text-center bg-slate-900/40 rounded-2xl border border-slate-800 text-slate-400 text-sm">
                  No blogs found matching the selected filters.
                </div>
              ) : (
                blogs.map((b) => (
                  <div
                    key={b.id}
                    className="cp-card p-6 space-y-4 hover:border-slate-700 transition flex flex-col justify-between"
                  >
                    <div className="space-y-3">
                      <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                        <div className="flex items-center space-x-2">
                          <span className="px-2 py-0.5 rounded bg-blue-500/10 text-blue-400 border border-blue-500/20 text-[10px] font-mono uppercase font-bold">
                            {b.category}
                          </span>
                          <span className="text-slate-500">•</span>
                          <Link
                            to={`/profile/${b.author}`}
                            className={`font-semibold hover:underline ${getRatingColor(b.authorRating)}`}
                          >
                            {b.author}
                          </Link>
                          <span className="text-slate-500">•</span>
                          <span className="text-slate-500 font-mono text-[11px]">
                            {formatDate(b.date)}
                          </span>
                        </div>

                        {b.status === "pending" && (
                          <span className="px-2 py-0.5 rounded bg-amber-500/15 text-amber-400 border border-amber-500/30 text-[10px] font-mono">
                            Pending Admin Review
                          </span>
                        )}
                      </div>

                      <Link
                        to={`/blogs/${b.id}`}
                        className="block text-lg font-bold text-white hover:text-blue-400 transition leading-snug"
                      >
                        {b.title}
                      </Link>

                      <p className="text-xs text-slate-300 leading-relaxed line-clamp-3">
                        {b.summary || b.content}
                      </p>
                    </div>

                    <div className="pt-4 border-t border-slate-800/80 flex items-center justify-between text-xs text-slate-400">
                      <Link
                        to={`/blogs/${b.id}`}
                        className="text-blue-400 hover:underline font-bold flex items-center space-x-1"
                      >
                        <span>Read Editorial Discussion</span>
                        <ArrowRight size={13} />
                      </Link>

                      <div className="flex items-center space-x-4 text-slate-500">
                        <button
                          type="button"
                          onClick={() => handleToggleBlogLike(b.id)}
                          aria-label={b.likedByMe ? "Unlike blog" : "Like blog"}
                          className={`inline-flex items-center space-x-1 px-2 py-1 rounded border transition ${
                            b.likedByMe
                              ? "bg-blue-600/20 text-blue-300 border-blue-500/40"
                              : "border-transparent hover:text-slate-200"
                          }`}
                        >
                          <ThumbsUp size={13} />
                          <span>{b.likesCount ?? 0}</span>
                        </button>
                        <div className="flex items-center space-x-1">
                          <MessageSquare size={13} />
                          <span>{b.commentsCount || (b.comments || []).length} comments</span>
                        </div>
                      </div>
                    </div>
                  </div>
                ))
              )}

              {blogsPagination.total_pages > 1 && (
                <div className="flex items-center justify-between pt-2 text-xs text-slate-400">
                  <span>
                    Page {blogsPagination.page} of {blogsPagination.total_pages}
                  </span>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      disabled={blogsPage <= 1}
                      onClick={() => setBlogsPage((p) => Math.max(1, p - 1))}
                      className="px-3 py-1.5 rounded bg-slate-800 hover:bg-slate-700 disabled:opacity-40 text-slate-200"
                    >
                      Previous
                    </button>
                    <button
                      type="button"
                      disabled={blogsPage >= blogsPagination.total_pages}
                      onClick={() => setBlogsPage((p) => p + 1)}
                      className="px-3 py-1.5 rounded bg-slate-800 hover:bg-slate-700 disabled:opacity-40 text-slate-200"
                    >
                      Next
                    </button>
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {/* WRITE / EDIT BLOG MODAL */}
      {showSubmitModal && (
        <div className="fixed inset-0 z-50 bg-black/80 flex items-center justify-center p-4">
          <div className="bg-slate-900 border border-slate-700 rounded-2xl max-w-xl w-full p-6 space-y-4 shadow-2xl">
            <div className="flex items-center justify-between border-b border-slate-800 pb-3">
              <div>
                <h3 className="text-base font-bold text-white flex items-center space-x-2">
                  <PenSquare size={16} className="text-blue-400" />
                  <span>{editingBlogId ? "Edit Blog Post" : "Submit a New Blog Post"}</span>
                </h3>
                <p className="text-xs text-slate-400">
                  {editingBlogId
                    ? "Update your post details."
                    : "Posts are submitted to Platform Admins for review prior to public listing."}
                </p>
              </div>
              <button
                onClick={() => setShowSubmitModal(false)}
                className="text-slate-400 hover:text-white"
              >
                ✕
              </button>
            </div>

            {modalError && (
              <div className="p-3 rounded-lg bg-rose-950/50 border border-rose-500/30 text-xs text-rose-300">
                {modalError}
              </div>
            )}

            {submitSuccess ? (
              <div className="p-6 text-center space-y-2 bg-emerald-950/60 border border-emerald-500/40 rounded-xl text-emerald-300">
                <CheckCircle size={32} className="mx-auto text-emerald-400" />
                <h4 className="font-bold text-sm">Blog Submitted Successfully!</h4>
                <p className="text-xs text-emerald-200/80">
                  Your blog has been submitted for admin approval. Once approved, it will appear in
                  the main blogs list.
                </p>
              </div>
            ) : (
              <form onSubmit={handlePostBlog} className="space-y-4 text-xs">
                <div className="space-y-1.5">
                  <label className="font-semibold text-slate-300 block">Blog Title *</label>
                  <input
                    type="text"
                    required
                    placeholder="e.g. Solution Analysis for Div. 2 Round #921"
                    value={newTitle}
                    onChange={(e) => setNewTitle(e.target.value)}
                    className="w-full bg-slate-950 border border-slate-700 rounded-lg p-2.5 text-white focus:outline-none focus:border-blue-500"
                  />
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <div className="space-y-1.5">
                    <label className="font-semibold text-slate-300 block">Category</label>
                    <select
                      value={newCategory}
                      onChange={(e) => setNewCategory(e.target.value)}
                      className="w-full bg-slate-950 border border-slate-700 rounded-lg p-2 text-white focus:outline-none focus:border-blue-500"
                    >
                      <option value="Editorials">Editorials</option>
                      <option value="Tutorials">Tutorials</option>
                      <option value="Announcements">Announcements</option>
                      <option value="Platform">Platform</option>
                      <option value="Community">Community</option>
                    </select>
                  </div>

                  <div className="space-y-1.5">
                    <label className="font-semibold text-slate-300 block">
                      Tags (comma-separated)
                    </label>
                    <input
                      type="text"
                      placeholder="graphs, dp, tutorial"
                      value={newTags}
                      onChange={(e) => setNewTags(e.target.value)}
                      className="w-full bg-slate-950 border border-slate-700 rounded-lg p-2 text-white focus:outline-none focus:border-blue-500 font-mono"
                    />
                  </div>
                </div>

                <div className="space-y-1.5">
                  <label className="font-semibold text-slate-300 block">Short Summary</label>
                  <input
                    type="text"
                    placeholder="One or two sentences summarizing the post..."
                    value={newSummary}
                    onChange={(e) => setNewSummary(e.target.value)}
                    className="w-full bg-slate-950 border border-slate-700 rounded-lg p-2.5 text-white focus:outline-none focus:border-blue-500"
                  />
                </div>

                <div className="space-y-1.5">
                  <label className="font-semibold text-slate-300 block">
                    Full Post Content / Editorial *
                  </label>
                  <textarea
                    rows={6}
                    required
                    placeholder="Write your detailed problem explanation, approach, and code..."
                    value={newContent}
                    onChange={(e) => setNewContent(e.target.value)}
                    className="w-full bg-slate-950 border border-slate-700 rounded-lg p-3 text-white focus:outline-none focus:border-blue-500 leading-relaxed font-mono text-xs"
                  />
                </div>

                <div className="flex justify-end space-x-2 pt-2">
                  <button
                    type="button"
                    onClick={() => setShowSubmitModal(false)}
                    className="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs font-semibold"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    disabled={submitBusy}
                    className="px-5 py-2 bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white rounded-lg text-xs font-bold transition shadow-md shadow-blue-500/25"
                  >
                    {submitBusy
                      ? "Saving..."
                      : editingBlogId
                        ? "Save Changes"
                        : "Submit for Admin Review"}
                  </button>
                </div>
              </form>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
