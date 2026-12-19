type BuildlyMarkProps = {
  className?: string;
};

export default function BuildlyMark({ className }: BuildlyMarkProps) {
  return (
    <svg className={className} viewBox="0 0 40 40" aria-hidden="true" focusable="false">
      <path d="M4 21 19 5l17 15-15 15z" fill="#284d77" />
      <path d="m19 5 17 15-15 15-7-7z" fill="#79b8d8" />
      <path d="m15 16 10 1 1 9-10-1z" fill="#ffc34f" />
    </svg>
  );
}
