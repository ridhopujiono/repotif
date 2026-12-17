import { lazy, Suspense } from 'react'
import { Link, Route, Routes } from 'react-router-dom'
import { ProtectedRoute } from './components/ProtectedRoute'
import { MainLayout } from './components/layout/MainLayout'
import { LoadingState } from './components/ui/States'
import { BookmarksPage } from './pages/BookmarksPage'
import { DownloadsPage } from './pages/DownloadsPage'
import { HomePage } from './pages/HomePage'
import { JournalsPage } from './pages/JournalsPage'
import { LibraryPage } from './pages/LibraryPage'
import { LoginPage } from './pages/LoginPage'
import { ProfilePage } from './pages/ProfilePage'
import { SearchPage } from './pages/SearchPage'
import { ThesesPage } from './pages/ThesesPage'

const LibraryDetailPage = lazy(() =>
  import('./pages/LibraryDetailPage').then((m) => ({ default: m.LibraryDetailPage })),
)
const JournalDetailPage = lazy(() =>
  import('./pages/JournalDetailPage').then((m) => ({ default: m.JournalDetailPage })),
)
const ThesisDetailPage = lazy(() =>
  import('./pages/ThesisDetailPage').then((m) => ({ default: m.ThesisDetailPage })),
)
const ManageDashboardPage = lazy(() =>
  import('./pages/ManageDashboardPage').then((m) => ({ default: m.ManageDashboardPage })),
)

function PageFallback() {
  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <LoadingState label="Memuat halaman..." />
    </div>
  )
}

export function App() {
  return (
    <Suspense fallback={<PageFallback />}>
      <Routes>
      <Route element={<MainLayout />}>
        <Route path="/" element={<HomePage />} />
        <Route path="/cari" element={<SearchPage />} />
        <Route path="/perpustakaan" element={<LibraryPage />} />
        <Route path="/perpustakaan/:id" element={<LibraryDetailPage />} />
        <Route path="/jurnal" element={<JournalsPage />} />
        <Route path="/jurnal/:id" element={<JournalDetailPage />} />
        <Route path="/skripsi" element={<ThesesPage />} />
        <Route path="/skripsi/:id" element={<ThesisDetailPage />} />
        <Route path="/unduhan" element={<DownloadsPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route
          path="/profil"
          element={
            <ProtectedRoute>
              <ProfilePage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/bookmark"
          element={
            <ProtectedRoute>
              <BookmarksPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/kelola"
          element={
            <ProtectedRoute allowedRoles={['admin', 'dosen']}>
              <ManageDashboardPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="*"
          element={
            <div className="mx-auto max-w-xl px-4 py-14 text-center">
              <p className="font-mono text-xs font-medium text-ink-secondary">404 NOT FOUND</p>
              <h1 className="mt-2 font-serif text-2xl font-semibold text-ink-primary">
                Halaman Tidak Ditemukan
              </h1>
              <p className="mt-2 text-sm text-ink-secondary">
                Alamat yang Anda tuju tidak tersedia di portal Repotif.
              </p>
              <div className="mt-6">
                <Link
                  to="/"
                  className="inline-flex min-h-[44px] items-center justify-center rounded bg-accent-primary px-5 py-2 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
                >
                  Kembali ke Beranda
                </Link>
              </div>
            </div>
          }
        />
      </Route>
    </Routes>
    </Suspense>
  )
}

export default App
