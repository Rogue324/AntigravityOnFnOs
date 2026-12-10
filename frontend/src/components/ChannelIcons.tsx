import React from 'react';

interface IconProps {
  className?: string;
}

/** QQ Penguin brand icon */
export const QQIcon: React.FC<IconProps> = ({ className = 'h-6 w-6' }) => (
  <svg viewBox="0 0 48 48" fill="none" className={className} aria-hidden="true">
    <rect width="48" height="48" rx="12" fill="#EBF6FF" />
    {/* Penguin body */}
    <path
      d="M24 9C17.6 9 13.5 13.8 13.5 20.5C13.5 21.6 13.6 22.6 13.8 23.5C11.4 25.8 10 29.2 10.6 31.3C11.1 32.8 12.6 31.6 14 29.9C14.7 32.1 16 34 17.7 35.3C15.9 36.1 14.8 37.3 15.1 38.4C15.5 39.8 19.2 39.7 22.8 38.5C23.2 38.6 23.6 38.6 24 38.6C24.4 38.6 24.8 38.6 25.2 38.5C28.8 39.7 32.5 39.8 32.9 38.4C33.2 37.3 32.1 36.1 30.3 35.3C32 34 33.3 32.1 34 29.9C35.4 31.6 36.9 32.8 37.4 31.3C38 29.2 36.6 25.8 34.2 23.5C34.4 22.6 34.5 21.6 34.5 20.5C34.5 13.8 30.4 9 24 9Z"
      fill="#1F2937"
    />
    {/* White belly */}
    <ellipse cx="24" cy="29.5" rx="7.2" ry="6.8" fill="#FFFFFF" />
    {/* Eyes */}
    <ellipse cx="20.4" cy="18.2" rx="1.8" ry="2.4" fill="#FFFFFF" />
    <ellipse cx="27.6" cy="18.2" rx="1.8" ry="2.4" fill="#FFFFFF" />
    <circle cx="20.8" cy="18.5" r="0.9" fill="#111827" />
    <circle cx="27.2" cy="18.5" r="0.9" fill="#111827" />
    {/* Beak */}
    <ellipse cx="24" cy="22.1" rx="4.2" ry="1.8" fill="#F59E0B" />
    {/* Red scarf */}
    <path
      d="M15.4 23.8C17.8 25.4 20.8 26.2 24 26.2C27.2 26.2 30.2 25.4 32.6 23.8L31.9 26.6C29.5 27.9 26.8 28.6 24 28.6C21.2 28.6 18.5 27.9 16.1 26.6L15.4 23.8Z"
      fill="#EF4444"
    />
    <path d="M18.2 26.8L17.2 31.5L20.5 31.9L21.1 27.6L18.2 26.8Z" fill="#DC2626" />
    {/* Feet */}
    <ellipse cx="18.8" cy="37.6" rx="3.8" ry="1.5" fill="#F59E0B" />
    <ellipse cx="29.2" cy="37.6" rx="3.8" ry="1.5" fill="#F59E0B" />
  </svg>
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
