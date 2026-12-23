export function CanadaPrivacy(props: { className?: string }) {
  const { className } = props;

  return (
    <svg
      className={className}
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 60 60"
      fill="none"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path
        className="stroke-txt-primary"
        d="M30 5L49 11V28C49 40.5 40.5 49.5 30 54 19.5 49.5 11 40.5 11 28V11Z"
      />
      <path
        className="stroke-txt-primary"
        d="M30 16l1.6 4.4 4.6-1.6-2 4 3.6 1.2-2.4 2.8 4 2.6-4.8 1 .6 2.8-3.4-1 .4 3.8h-3.2l.4-3.8-3.4 1 .6-2.8-4.8-1 4-2.6-2.4-2.8 3.6-1.2-2-4 4.6 1.6z"
      />
    </svg>
  );
}
