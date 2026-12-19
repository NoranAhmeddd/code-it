import React from "react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { AppProvider } from "../app/context/AppContext";
import BlogsPage from "../app/pages/BlogsPage";
import api from "../app/services/api";

function jsonResponse(data: unknown, status = 200) {
  return Promise.resolve(
    new Response(JSON.stringify(data), {
      status,
      headers: { "Content-Type": "application/json" },
    }),
  );
}

describe("Blogs, comments, and editorials backend integration", () => {
  const originalFetch = globalThis.fetch;

  beforeEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
    localStorage.clear();
  });

  it("loads paginated blogs and creates a new blog via backend API", async () => {
    localStorage.setItem("codearena_token", "jwt-blog-token");

    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url === "/api/blogs" && init?.method === "POST") {
        const body = JSON.parse(String(init.body));
        return jsonResponse(
          {
            blog_id: 2,
            author_id: 7,
            author: "tourist",
            title: body.title,
            category: body.category,
            content: body.content,
            status: "pending",
            tags: body.tags,
            created_at: "2026-12-19T10:00:00Z",
          },
          201,
        );
      }
      if (url.startsWith("/api/blogs")) {
        return jsonResponse({
          items: [
            {
              blog_id: 1,
              author_id: 7,
              author: "tourist",
              author_rating: 3800,
              title: "Binary Search Guide",
              category: "Tutorials",
              summary: "Learn binary search invariants.",
              content: "Full binary search guide content.",
              status: "approved",
              published_at: "2026-12-18T10:00:00Z",
              created_at: "2026-12-18T10:00:00Z",
              tags: ["binary-search"],
              comments_count: 1,
            },
          ],
          pagination: { page: 1, limit: 10, total: 1, total_pages: 1 },
        });
      }
      return jsonResponse({});
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/blogs"]}>
          <Routes>
            <Route path="/blogs" element={<BlogsPage />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    expect(await screen.findByText("Binary Search Guide")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /Write Blog Post/i }));
    fireEvent.change(screen.getByPlaceholderText(/Solution Analysis/i), {
      target: { value: "Segment Tree Notes" },
    });
    fireEvent.change(screen.getByPlaceholderText(/Write your detailed problem explanation/i), {
      target: { value: "Detailed explanation of segment trees with lazy updates." },
    });
    fireEvent.click(screen.getByRole("button", { name: /Submit for Admin Review/i }));

    expect(await screen.findByText("Blog Submitted Successfully!")).toBeInTheDocument();
  });

  it("loads blog detail, paginated comments, and problem editorial", async () => {
    localStorage.setItem("codearena_token", "jwt-blog-token");

    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url === "/api/blogs/1/comments" && init?.method === "POST") {
        return jsonResponse(
          {
            comment_id: 20,
            blog_id: 1,
            user_id: 7,
            author: "tourist",
            author_rating: 3800,
            content: "Very helpful!",
            upvotes_count: 0,
            created_at: "2026-12-19T11:00:00Z",
          },
          201,
        );
      }
      if (url.startsWith("/api/blogs/1/comments")) {
        return jsonResponse({
          items: [
            {
              comment_id: 10,
              blog_id: 1,
              user_id: 7,
              author: "tourist",
              author_rating: 3800,
              content: "Initial comment",
              upvotes_count: 2,
              created_at: "2026-12-18T12:00:00Z",
            },
          ],
          pagination: { page: 1, limit: 20, total: 1, total_pages: 1 },
        });
      }
      if (url === "/api/blogs/1") {
        return jsonResponse({
          blog_id: 1,
          author_id: 7,
          author: "tourist",
          author_rating: 3800,
          title: "Binary Search Guide",
          category: "Tutorials",
          content: "Full binary search guide content.",
          status: "approved",
          created_at: "2026-12-18T10:00:00Z",
          tags: ["binary-search"],
        });
      }
      if (url === "/api/problems/DEMO001/editorial") {
        return jsonResponse({
          editorial_id: 1,
          problem_id: 1,
          problem_code: "DEMO001",
          problem_title: "Two Sum",
          author_id: 1,
          author: "admin",
          title: "O(n) Hash Map",
          content: "Store visited complements in a map.",
          time_complexity: "O(n)",
          space_complexity: "O(n)",
          is_published: true,
        });
      }
      return jsonResponse({});
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/blogs/1"]}>
          <Routes>
            <Route path="/blogs/:id" element={<BlogsPage />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    expect(await screen.findByText("Initial comment")).toBeInTheDocument();

    fireEvent.change(screen.getByPlaceholderText(/Share your thoughts/i), {
      target: { value: "Very helpful!" },
    });
    fireEvent.click(screen.getByRole("button", { name: /Post Comment/i }));

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "/api/blogs/1/comments",
        expect.objectContaining({ method: "POST" }),
      );
    });

    const ed = await api.getProblemEditorial("DEMO001");
    expect(ed?.title).toBe("O(n) Hash Map");
    expect(ed?.timeComplexity).toBe("O(n)");
  });
});
