import type { ReactNode } from 'react'

export interface HeaderProps {
  children?: ReactNode
}

export default function Header({ children }: HeaderProps) {
  return (
    <header className="sticky top-0 z-10 border-b border-gray-200 bg-white">
      <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4">
        <a href="/" className="text-lg font-bold text-brand-600">
          Suzuki Dealer
        </a>
        <nav className="hidden items-center gap-6 text-sm font-medium text-gray-700 md:flex">
          <a href="/mobil" className="hover:text-brand-600">
            Mobil
          </a>
          <a href="/promo" className="hover:text-brand-600">
            Promo
          </a>
          <a href="/news" className="hover:text-brand-600">
            Berita
          </a>
          <a href="/faq" className="hover:text-brand-600">
            FAQ
          </a>
        </nav>
        <div className="flex items-center gap-2">{children}</div>
      </div>
    </header>
  )
}
