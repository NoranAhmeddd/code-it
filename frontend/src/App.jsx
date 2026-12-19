import React, { Suspense, lazy } from "react";
import { createBrowserRouter, RouterProvider, Navigate, useLocation } from "react-router-dom";
import { AppProvider, useApp } from "./app/context/AppContext";
import MainLayout from "./app/layouts/MainLayout";

// Lazy load all pages for optimal bundle and initial load speed
const AuthPage = lazy(() => import("./app/pages/AuthPage"));
const StudentDashboard = lazy(() => import("./app/pages/StudentDashboard"));
const ProblemsPage = lazy(() => import("./app/pages/ProblemsPage"));
const ProblemDetailPage = lazy(() => import("./app/pages/ProblemDetailPage"));
const ContestsPage = lazy(() => import("./app/pages/ContestsPage"));
const ContestDetailPage = lazy(() => import("./app/pages/ContestDetailPage"));
const CoursesPage = lazy(() => import("./app/pages/CoursesPage"));
const CourseDetailPage = lazy(() => import("./app/pages/CourseDetailPage"));
const LessonPage = lazy(() => import("./app/pages/LessonPage"));
const AssignmentsPage = lazy(() => import("./app/pages/AssignmentsPage"));
const AssignmentDetailPage = lazy(() => import("./app/pages/AssignmentDetailPage"));
const RankingsPage = lazy(() => import("./app/pages/RankingsPage"));
const UserProfilePage = lazy(() => import("./app/pages/UserProfilePage"));
const TeacherDashboard = lazy(() => import("./app/pages/TeacherDashboard"));
const TeacherCoursesPage = lazy(() => import("./app/pages/TeacherCoursesPage"));
const TeacherAssignmentsPage = lazy(() => import("./app/pages/TeacherAssignmentsPage"));
const TeacherStudentsPage = lazy(() => import("./app/pages/TeacherStudentsPage"));
const AdminDashboard = lazy(() => import("./app/pages/AdminDashboard"));
const ClassroomPage = lazy(() => import("./app/pages/ClassroomPage"));
const BlogsPage = lazy(() => import("./app/pages/BlogsPage"));
const ContributePage = lazy(() => import("./app/pages/ContributePage"));
const LandingPage = lazy(() => import("./app/pages/LandingPage"));

// Lightweight Fallback Loading Spinner
function PageLoader() {
  return (
    <div className="min-h-screen lum-shell lum-adapt flex flex-col items-center justify-center space-y-4">
      <div className="relative w-12 h-12">
        <div
          className="absolute inset-0 rounded-full opacity-25 animate-ping"
          style={{ background: "var(--lum-primary-glow)" }}
        />
        <div
          className="w-12 h-12 rounded-full border-[3px] border-t-transparent animate-spin"
          style={{ borderColor: "var(--lum-primary)", borderTopColor: "transparent" }}
        />
      </div>
      <div
        className="text-[11px] uppercase font-mono tracking-[0.22em]"
        style={{ color: "var(--lum-ink-muted)" }}
      >
        Initializing Luminous Engine...
      </div>
    </div>
  );
}

export function RequireAuth({ children }) {
  const { isAuthenticated, authChecked, authError, retryAuth, logout } = useApp();
  const location = useLocation();

  if (!authChecked) {
    return <PageLoader />;
  }
  if (authError) {
    return (
      <div className="min-h-screen lum-shell lum-adapt flex items-center justify-center p-4">
        <div className="lum-card-elevated max-w-md w-full p-7 space-y-4 text-center">
          <div className="lum-display text-xl font-bold" style={{ color: "var(--lum-ink)" }}>
            Unable to connect to CodeArena
          </div>
          <p className="text-xs leading-relaxed" style={{ color: "var(--lum-ink-muted)" }}>
            {authError}
          </p>
          <div className="flex items-center justify-center gap-3 pt-1">
            <button type="button" onClick={retryAuth} className="lum-btn-energy px-5 py-2.5 text-xs">
              Retry
            </button>
            <button type="button" onClick={logout} className="lum-btn-secondary px-5 py-2.5 text-xs">
              Go to Login
            </button>
          </div>
        </div>
      </div>
    );
  }
  if (!isAuthenticated) {
    return <Navigate to="/login" replace state={{ from: location }} />;
  }
  return children || <MainLayout />;
}

const router = createBrowserRouter([
  {
    path: "/",
    element: <Navigate to="/login" replace />,
  },
  {
    path: "/login",
    element: (
      <Suspense fallback={<PageLoader />}>
        <AuthPage initialMode="login" />
      </Suspense>
    ),
  },
  {
    path: "/register",
    element: (
      <Suspense fallback={<PageLoader />}>
        <AuthPage initialMode="register" />
      </Suspense>
    ),
  },
  {
    path: "/signup",
    element: (
      <Suspense fallback={<PageLoader />}>
        <AuthPage initialMode="register" />
      </Suspense>
    ),
  },
  {
    path: "/landing",
    element: (
      <Suspense fallback={<PageLoader />}>
        <LandingPage />
      </Suspense>
    ),
  },
  {
    element: <RequireAuth />,
    children: [
      {
        path: "/dashboard",
        element: (
          <Suspense fallback={<PageLoader />}>
            <StudentDashboard />
          </Suspense>
        ),
      },
      {
        path: "/problems",
        element: (
          <Suspense fallback={<PageLoader />}>
            <ProblemsPage />
          </Suspense>
        ),
      },
      {
        path: "/problems/:id",
        element: (
          <Suspense fallback={<PageLoader />}>
            <ProblemDetailPage />
          </Suspense>
        ),
      },
      {
        path: "/contests",
        element: (
          <Suspense fallback={<PageLoader />}>
            <ContestsPage />
          </Suspense>
        ),
      },
      {
        path: "/contests/:id",
        element: (
          <Suspense fallback={<PageLoader />}>
            <ContestDetailPage />
          </Suspense>
        ),
      },
      {
        path: "/contests/:contestId/problems/:id",
        element: (
          <Suspense fallback={<PageLoader />}>
            <ProblemDetailPage />
          </Suspense>
        ),
      },
      {
        path: "/courses",
        element: (
          <Suspense fallback={<PageLoader />}>
            <CoursesPage />
          </Suspense>
        ),
      },
      {
        path: "/courses/:id",
        element: (
          <Suspense fallback={<PageLoader />}>
            <CourseDetailPage />
          </Suspense>
        ),
      },
      {
        path: "/courses/:courseId/lessons/:lessonId",
        element: (
          <Suspense fallback={<PageLoader />}>
            <LessonPage />
          </Suspense>
        ),
      },
      {
        path: "/assignments",
        element: (
          <Suspense fallback={<PageLoader />}>
            <AssignmentsPage />
          </Suspense>
        ),
      },
      {
        path: "/assignments/:id",
        element: (
          <Suspense fallback={<PageLoader />}>
            <AssignmentDetailPage />
          </Suspense>
        ),
      },
      {
        path: "/rankings",
        element: (
          <Suspense fallback={<PageLoader />}>
            <RankingsPage />
          </Suspense>
        ),
      },
      {
        path: "/blogs",
        element: (
          <Suspense fallback={<PageLoader />}>
            <BlogsPage />
          </Suspense>
        ),
      },
      {
        path: "/blogs/:id",
        element: (
          <Suspense fallback={<PageLoader />}>
            <BlogsPage />
          </Suspense>
        ),
      },
      {
        path: "/contribute",
        element: (
          <Suspense fallback={<PageLoader />}>
            <ContributePage />
          </Suspense>
        ),
      },
      {
        path: "/profile/:username",
        element: (
          <Suspense fallback={<PageLoader />}>
            <UserProfilePage />
          </Suspense>
        ),
      },
      {
        path: "/teacher",
        element: (
          <Suspense fallback={<PageLoader />}>
            <TeacherDashboard />
          </Suspense>
        ),
      },
      {
        path: "/teacher/courses",
        element: (
          <Suspense fallback={<PageLoader />}>
            <TeacherCoursesPage />
          </Suspense>
        ),
      },
      {
        path: "/teacher/assignments",
        element: (
          <Suspense fallback={<PageLoader />}>
            <TeacherAssignmentsPage />
          </Suspense>
        ),
      },
      {
        path: "/teacher/students",
        element: (
          <Suspense fallback={<PageLoader />}>
            <TeacherStudentsPage />
          </Suspense>
        ),
      },
      {
        path: "/admin",
        element: (
          <Suspense fallback={<PageLoader />}>
            <AdminDashboard />
          </Suspense>
        ),
      },
      {
        path: "/classroom",
        element: (
          <Suspense fallback={<PageLoader />}>
            <ClassroomPage />
          </Suspense>
        ),
      },
      {
        path: "*",
        element: <Navigate to="/dashboard" replace />,
      },
    ],
  },
]);

export default function App() {
  return (
    <AppProvider>
      <RouterProvider router={router} />
    </AppProvider>
  );
}
