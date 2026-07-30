import React from 'react'

export function LogoMark({ size = 36, className = '' }) {
  return (
    <svg
      className={`dayantra-logo-mark ${className}`}
      width={size}
      height={size}
      viewBox="0 0 210 240"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
    >
      <defs>
        {/* Main D Gradient */}
        <linearGradient id="dayantra-d-main-grad" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stopColor="#1d6df2" />
          <stop offset="50%" stopColor="#2563eb" />
          <stop offset="100%" stopColor="#3b82f6" />
        </linearGradient>

        {/* D Shadow Overlay */}
        <linearGradient id="dayantra-d-overlay-grad" x1="30%" y1="10%" x2="100%" y2="90%">
          <stop offset="0%" stopColor="#1e40af" stopOpacity="0" />
          <stop offset="50%" stopColor="#1e3a8a" stopOpacity="0.35" />
          <stop offset="100%" stopColor="#1d4ed8" stopOpacity="0.75" />
        </linearGradient>

        {/* Top-Left Teal/Emerald Gradient */}
        <linearGradient id="dayantra-block-teal" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stopColor="#00c4b4" />
          <stop offset="100%" stopColor="#059669" />
        </linearGradient>

        {/* Top-Right Blue Gradient */}
        <linearGradient id="dayantra-block-blue" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stopColor="#2563eb" />
          <stop offset="100%" stopColor="#1d4ed8" />
        </linearGradient>

        {/* Bottom-Left Cyan Gradient */}
        <linearGradient id="dayantra-block-cyan" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stopColor="#00b4d8" />
          <stop offset="100%" stopColor="#0284c7" />
        </linearGradient>
      </defs>

      {/* Main D Outer Loop */}
      <path
        d="M 75 20 H 125 C 168 20 200 52 200 120 C 200 188 168 220 125 220 H 75 C 60 220 48 208 48 193 C 48 178 60 166 75 166 H 120 C 145 166 156 146 156 120 C 156 94 145 74 120 74 H 75 C 60 74 48 62 48 47 C 48 32 60 20 75 20 Z"
        fill="url(#dayantra-d-main-grad)"
      />

      {/* D Shadow Fold */}
      <path
        d="M 125 20 C 168 20 200 52 200 120 C 200 188 168 220 125 220 C 152 188 156 148 156 120 C 156 92 152 52 125 20 Z"
        fill="url(#dayantra-d-overlay-grad)"
      />

      {/* 3 Pixel Blocks */}
      {/* Top-Left Teal */}
      <rect x="15" y="90" width="35" height="35" rx="9" fill="url(#dayantra-block-teal)" />

      {/* Top-Right Blue */}
      <rect x="57" y="90" width="35" height="35" rx="9" fill="url(#dayantra-block-blue)" />

      {/* Bottom-Left Cyan */}
      <rect x="23" y="133" width="27" height="27" rx="7" fill="url(#dayantra-block-cyan)" />
    </svg>
  )
}

export default function Logo({
  variant = 'full',
  size = 38,
  showTagline = false,
  className = '',
}) {
  if (variant === 'mark') {
    return <LogoMark size={size} className={className} />
  }

  return (
    <div className={`dayantra-logo-container ${className}`}>
      <LogoMark size={size} />
      <div className="dayantra-logo-text">
        <div className="dayantra-brand-name">Dayantra</div>
        <div className="dayantra-brand-sub">BUSINESS OS</div>
        {showTagline && (
          <div className="dayantra-brand-tagline">
            Satu Sistem. Semua Solusi. Tumbuh Bersama.
          </div>
        )}
      </div>
    </div>
  )
}
