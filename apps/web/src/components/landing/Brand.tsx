import { AudioLines } from "lucide-react";

export function Brand() {
  return (
    <a className="ff-brand" href="#inicio" aria-label="Nummo, início">
      <span>
        <AudioLines size={23} strokeWidth={2.2} />
      </span>
      nummo<span className="ff-brand-dot">.</span>
    </a>
  );
}
