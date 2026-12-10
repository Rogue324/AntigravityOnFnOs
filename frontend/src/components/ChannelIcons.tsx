import React from 'react';

interface IconProps {
  className?: string;
}

/** Official QQ Penguin icon from im.qq.com */
export const QQIcon: React.FC<IconProps> = ({ className = 'h-6 w-6' }) => (
  <span
    className={`inline-flex items-center justify-center overflow-hidden rounded-xl bg-white p-1 ring-1 ring-slate-200/80 dark:ring-slate-700/80 ${className}`}
  >
    <img src="./qq-icon.png" alt="QQ" className="h-full w-full object-contain" />
  </span>
);

/** WeChat twin-bubbles brand icon */
export const WeChatIcon: React.FC<IconProps> = ({ className = 'h-6 w-6' }) => (
  <svg viewBox="0 0 48 48" fill="none" className={className} aria-hidden="true">
    <rect width="48" height="48" rx="12" fill="#07C160" />
    {/* Back bubble */}
    <path
      d="M20.2 13C13.9 13 9 17.1 9 22.3C9 25.2 10.6 27.8 13.1 29.5L12 33L15.8 31.1C17.2 31.5 18.7 31.7 20.2 31.7C20.6 31.7 21 31.7 21.4 31.6C21.1 30.8 20.9 29.9 20.9 29C20.9 24.3 25.2 20.5 30.6 20.5C30.9 20.5 31.2 20.5 31.5 20.5C30.6 16.2 25.9 13 20.2 13Z"
      fill="#FFFFFF"
    />
    {/* Front bubble */}
    <path
      d="M30.8 22C26.1 22 22.3 25.2 22.3 29.1C22.3 33 26.1 36.2 30.8 36.2C32 36.2 33.1 36 34.2 35.6L37.2 37.1L36.4 34.3C38.2 33 39.3 31.2 39.3 29.1C39.3 25.2 35.5 22 30.8 22Z"
      fill="#D9F9E6"
    />
    {/* Eyes on back bubble */}
    <circle cx="16.5" cy="19.6" r="1.4" fill="#07C160" />
    <circle cx="23.5" cy="19.6" r="1.4" fill="#07C160" />
    {/* Eyes on front bubble */}
    <circle cx="28" cy="27.8" r="1.2" fill="#07C160" />
    <circle cx="33.6" cy="27.8" r="1.2" fill="#07C160" />
  </svg>
);

/** Telegram paper-plane brand icon */
export const TelegramIcon: React.FC<IconProps> = ({ className = 'h-6 w-6' }) => (
  <svg viewBox="0 0 48 48" fill="none" className={className} aria-hidden="true">
    <rect width="48" height="48" rx="12" fill="#26A5E4" />
    <path
      d="M35.8 14.3L31.9 33.3C31.6 34.6 30.8 34.9 29.7 34.3L23.5 29.7L20.5 32.6C20.2 32.9 19.9 33.2 19.2 33.2L19.7 26.9L31.2 16.5C31.7 16.1 31.1 15.8 30.4 16.2L16.2 25.2L10.1 23.3C8.8 22.9 8.8 22 10.4 21.4L34.2 12.2C35.3 11.8 36.2 12.5 35.8 14.3Z"
      fill="#FFFFFF"
    />
  </svg>
);
