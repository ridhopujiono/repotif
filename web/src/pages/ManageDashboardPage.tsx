import { useState } from 'react'
import { useAuth } from '../context/AuthContext'
import { ManageDownloadsPanel } from './manage/ManageDownloadsPanel'
import { ManageJournalsPanel } from './manage/ManageJournalsPanel'
import { ManageLibraryPanel } from './manage/ManageLibraryPanel'
import { ManageMasterPanel } from './manage/ManageMasterPanel'
import { ManageThesesPanel } from './manage/ManageThesesPanel'
import { ManageUsersPanel } from './manage/ManageUsersPanel'

type ManageTab = 'library' | 'journals' | 'theses' | 'downloads' | 'master' | 'users'

export function ManageDashboardPage() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'

  const tabs: Array<{ id: ManageTab; label: string }> = isAdmin
    ? [
        { id: 'library', label: 'Buku & Bahan Ajar' },
        { id: 'journals', label: 'Jurnal' },
        { id: 'theses', label: 'Skripsi' },
        { id: 'downloads', label: 'Pusat Unduhan' },
        { id: 'master', label: 'Prodi, MK & Pengumuman' },
        { id: 'users', label: 'Pengguna' },
      ]
    : [
        { id: 'library', label: 'Bahan Ajar' },
        { id: 'journals', label: 'Jurnal' },
      ]

  const [activeTab, setActiveTab] = useState<ManageTab>('library')

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
      <header className="border-b border-hairline pb-5">
        <h1 className="font-serif text-[28px] font-semibold text-ink-primary">
          Dashboard Kelola {isAdmin ? 'Administrator' : 'Dosen'}
        </h1>
        <p className="mt-1 text-sm text-ink-secondary">
          {isAdmin
            ? 'Pengelolaan penuh seluruh katalog, dokumen resmi, data master, dan akun pengguna.'
            : 'Unggah dan kelola bahan ajar perkuliahan serta publikasi jurnal ilmiah Anda.'}
        </p>

        <div role="tablist" aria-label="Menu pengelolaan" className="mt-5 flex flex-wrap gap-2">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              role="tab"
              aria-selected={activeTab === tab.id}
              onClick={() => setActiveTab(tab.id)}
              className={`min-h-[44px] rounded border px-4 text-sm font-medium transition-colors ${
                activeTab === tab.id
                  ? 'border-accent-primary bg-accent-primary text-white'
                  : 'border-hairline bg-surface text-ink-primary hover:bg-subtle'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </div>
      </header>

      <div className="mt-6">
        {activeTab === 'library' ? <ManageLibraryPanel /> : null}
        {activeTab === 'journals' ? <ManageJournalsPanel /> : null}
        {isAdmin && activeTab === 'theses' ? <ManageThesesPanel /> : null}
        {isAdmin && activeTab === 'downloads' ? <ManageDownloadsPanel /> : null}
        {isAdmin && activeTab === 'master' ? <ManageMasterPanel /> : null}
        {isAdmin && activeTab === 'users' ? <ManageUsersPanel /> : null}
      </div>
    </div>
  )
}
