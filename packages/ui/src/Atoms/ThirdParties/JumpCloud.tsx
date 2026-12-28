import type { ComponentProps } from "react";

// Placeholder lettermark until the official JumpCloud mark is supplied.
export function JumpCloud(props: ComponentProps<"svg">) {
  return (
    <svg
      viewBox="0 0 48 48"
      xmlns="http://www.w3.org/2000/svg"
      {...props}
    >
      <rect
        x="6"
        y="6"
        width="36"
        height="36"
        rx="9"
        fill="currentColor"
      />
      <text
        x="24"
        y="31"
        fill="var(--color-level-0, #fff)"
        fontFamily="ui-sans-serif, system-ui, -apple-system, sans-serif"
        fontSize="18"
        fontWeight="700"
        textAnchor="middle"
      >
        JC
      </text>
    </svg>
  );
}
