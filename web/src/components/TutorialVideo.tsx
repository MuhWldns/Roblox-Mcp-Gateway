export interface TutorialVideoProps {
  className?: string;
  autoPlay?: boolean;
}

export default function TutorialVideo({ className = "" }: TutorialVideoProps) {
  return (
    <section
      aria-labelledby="tutorial-video-title"
      className={`bg-white border border-border rounded-2xl p-5 sm:p-8 shadow-sm ${className}`}
    >
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
        <div>
          <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-red/10 border border-red/20 text-red text-xs font-bold tracking-wide uppercase mb-2">
            <span>Video Tutorial</span>
            <span>·</span>
            <span>1:40</span>
          </div>
          <h2
            id="tutorial-video-title"
            className="text-2xl sm:text-3xl font-bold text-navy tracking-tight"
          >
            Panduan Menghubungkan Buildly ke Studio &amp; AI
          </h2>
          <p className="text-sm sm:text-base text-text-secondary mt-1 max-w-2xl">
            Pelajari alur lengkap mulai dari sign in akun Roblox, menjalankan Buildly Companion di Windows,
            hingga menambahkan konektor AI ke ChatGPT atau Claude.
          </p>
        </div>
      </div>

      <div className="relative w-full aspect-video rounded-xl overflow-hidden bg-navy border border-border shadow-inner group">
        <video
          className="w-full h-full object-contain"
          controls
          preload="metadata"
          poster="/videos/tutorial-poster.jpg"
          playsInline
        >
          <source src="/videos/buildly-tutorial.mp4" type="video/mp4" />
          Browser Anda tidak mendukung tag video. Silakan unduh video tutorial secara langsung.
        </video>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 mt-6 pt-6 border-t border-border">
        <div className="flex items-start gap-3">
          <span className="shrink-0 w-6 h-6 rounded-full bg-surface-alt border border-border text-navy text-xs font-bold flex items-center justify-center">
            1
          </span>
          <div>
            <h3 className="text-xs font-bold text-navy uppercase tracking-wider">Windows Companion</h3>
            <p className="text-xs text-text-secondary mt-0.5">Jalankan di PC yang sama dengan Roblox Studio.</p>
          </div>
        </div>
        <div className="flex items-start gap-3">
          <span className="shrink-0 w-6 h-6 rounded-full bg-surface-alt border border-border text-navy text-xs font-bold flex items-center justify-center">
            2
          </span>
          <div>
            <h3 className="text-xs font-bold text-navy uppercase tracking-wider">Deteksi Sesi</h3>
            <p className="text-xs text-text-secondary mt-0.5">Buka project di Studio; Companion mendeteksi otomatis.</p>
          </div>
        </div>
        <div className="flex items-start gap-3">
          <span className="shrink-0 w-6 h-6 rounded-full bg-surface-alt border border-border text-navy text-xs font-bold flex items-center justify-center">
            3
          </span>
          <div>
            <h3 className="text-xs font-bold text-navy uppercase tracking-wider">Konektor AI</h3>
            <p className="text-xs text-text-secondary mt-0.5">Masukkan endpoint /mcp ke ChatGPT atau Claude.</p>
          </div>
        </div>
      </div>
    </section>
  );
}
