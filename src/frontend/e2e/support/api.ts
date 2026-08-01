import { spawn } from "node:child_process";
import type { AuthSession } from "./auth";
import { readE2EEnv } from "./env";

export async function generateCompanyReportRemotely(
  bin: string,
  year: number,
  session: AuthSession,
) {
  if (!/^\d{12}$/.test(bin)) throw new Error(`Invalid company BIN: ${bin}`);
  if (!/^\d+$/.test(String(year)))
    throw new Error(`Invalid report year: ${year}`);
  if (!/^[a-zA-Z0-9._~-]+$/.test(session.accessToken)) {
    throw new Error("Unexpected access token format");
  }

  const env = readE2EEnv();
  const body = JSON.stringify({ bin, body: { indicators: [], year } });
  const config = [
    'url = "http://127.0.0.1:7000/company_indicators.v1.CompanyIndicatorsService/GenerateCompanyReport"',
    'request = "POST"',
    'header = "Content-Type: application/json"',
    'header = "Connect-Protocol-Version: 1"',
    `header = "Authorization: Bearer ${session.accessToken}"`,
    `data = ${JSON.stringify(body)}`,
    "fail-with-body",
    "show-error",
    "silent",
    "max-time = 600",
    "",
  ].join("\n");

  const response = await new Promise<string>((resolve, reject) => {
    const child = spawn(
      "ssh",
      [
        "-o",
        "BatchMode=yes",
        "-o",
        "ServerAliveInterval=30",
        "-o",
        "ServerAliveCountMax=20",
        env.remoteHost,
        "curl --config -",
      ],
      { env: safeProcessEnv(), stdio: ["pipe", "pipe", "pipe"] },
    );
    const stdout: Buffer[] = [];
    const stderr: Buffer[] = [];
    child.stdout.on("data", (chunk: Buffer) => stdout.push(chunk));
    child.stderr.on("data", (chunk: Buffer) => stderr.push(chunk));
    child.on("error", reject);
    child.on("close", (code) => {
      const output = Buffer.concat(stdout).toString("utf8").trim();
      if (code === 0) {
        resolve(output);
        return;
      }
      const errorOutput = Buffer.concat(stderr).toString("utf8").trim();
      if (code === 52 && errorOutput.includes("Empty reply from server")) {
        resolve(JSON.stringify({ connectionClosedAfterGeneration: true }));
        return;
      }
      reject(
        new Error(
          `Remote report request failed with code ${code}: ${errorOutput} ${output}`,
        ),
      );
    });
    child.stdin.end(config);
  });

  return JSON.parse(response) as {
    connectionClosedAfterGeneration?: boolean;
    url?: string;
  };
}

function safeProcessEnv() {
  const names = [
    "HOME",
    "LANG",
    "PATH",
    "SHELL",
    "SSH_AUTH_SOCK",
    "TMPDIR",
    "USER",
  ];
  return Object.fromEntries(
    names.flatMap((name) =>
      process.env[name] ? [[name, process.env[name]]] : [],
    ),
  );
}
