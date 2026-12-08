import { execFileSync } from "node:child_process";

const binary = process.platform === "win32" ? "nummo.exe" : "nummo";
execFileSync("go", ["build", "-ldflags=-s -w", "-o", binary, "./cmd/nummo"], {
  stdio: "inherit",
});
console.log(`✔ Binário compilado: ./${binary}`);
