// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import { clsx } from "clsx";
import { useId } from "react";

const LEAF_PATH =
  "M12.4 3.6l1.55 3.75 2.6-1.15-.75 3.35 3.25-.45-1.15 2.1 1.5 1.4-4.45.35.45 2.15-3.2-1.3-3.2 1.3.45-2.15-4.45-.35 1.5-1.4-1.15-2.1 3.25.45-.75-3.35 2.6 1.15z";

type Props = {
  className?: string;
  withPicto?: boolean;
};

// Canada Compliance brand logo: maple-leaf picto + "Canada Compliance" wordmark.
export function Logo({ className, withPicto }: Props) {
  const id = useId();
  if (withPicto) {
    return (
      <svg
        xmlns="http://www.w3.org/2000/svg"
        fill="none"
        className={clsx(className, "aspect-[176/24]")}
        viewBox="0 0 176 24"
      >
        <mask id={`${id}-a`} maskUnits="userSpaceOnUse">
          <rect width="24" height="24" x="0" fill="#fff" rx="5.2" />
          <path fill="#000" d={LEAF_PATH} transform="translate(0 2.65)" />
        </mask>
        <rect
          width="24"
          height="24"
          x="0"
          fill="var(--color-txt-tertiary)"
          rx="5.2"
          mask={`url(#${id}-a)`}
        />
        <text
          x="31"
          y="17"
          fill="var(--color-txt-tertiary)"
          fontFamily="ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif"
          fontSize="14"
          fontWeight="600"
          letterSpacing="-0.2"
        >
          Canada Compliance
        </text>
      </svg>
    );
  }
  return (
    <svg
      className={className}
      xmlns="http://www.w3.org/2000/svg"
      fill="none"
      width={148}
      height={20}
      viewBox="0 0 148 20"
    >
      <text
        x="0"
        y="15"
        fill="currentColor"
        fontFamily="ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif"
        fontSize="14"
        fontWeight="600"
        letterSpacing="-0.2"
      >
        Canada Compliance
      </text>
    </svg>
  );
}
