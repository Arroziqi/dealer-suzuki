export default function Footer() {
  return (
    <footer className="border-t border-gray-200 bg-white">
      <div className="mx-auto max-w-6xl px-4 py-8">
        <div className="flex flex-col items-center justify-between gap-4 text-sm text-gray-500 md:flex-row">
          <p className="font-semibold text-gray-700">Suzuki Dealer</p>
          <p>© {new Date().getFullYear()} Suzuki Dealer. Semua harga merupakan estimasi.</p>
        </div>
      </div>
    </footer>
  )
}
