import { test, expect } from "@playwright/test";
import {
  cp,
  mkdtemp,
  readFile,
  writeFile,
  mkdir,
  rm,
  realpath,
  stat,
} from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { spawn, execFile } from "node:child_process";
import type { ChildProcess } from "node:child_process";
import type { Archive } from "../src/lib/api.ts";
import { promisify } from "node:util";
import net from "node:net";
const execute = promisify(execFile);
const repo = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "../..",
);
const origin = "http://127.0.0.1:18789";
let fixture = "";
let password = "";
let volume = "";
const children: ChildProcess[] = [];
async function ready(url: string, child: ChildProcess) {
  for (let i = 0; i < 150; i++) {
    if (child.exitCode !== null)
      throw Error("Acceptance server exited before readiness");
    try {
      const response = await fetch(url);
      if (response.ok) return;
    } catch {}
    await new Promise((resolve) => setTimeout(resolve, 200));
  }
  throw Error("Acceptance server readiness timed out");
}
async function stop(child: ChildProcess) {
  if (child.exitCode !== null) return;
  const ended = new Promise<void>((resolve) =>
    child.once("exit", () => resolve()),
  );
  child.kill("SIGTERM");
  await Promise.race([
    ended,
    new Promise<void>((resolve) => setTimeout(resolve, 3000)),
  ]);
  if (child.exitCode === null) {
    child.kill("SIGKILL");
    await ended;
  }
}

async function availablePort(port: number) {
  await new Promise<void>((resolve, reject) => {
    const server = net.createServer();
    server.once("error", () =>
      reject(new Error("Acceptance port " + port + " is already occupied")),
    );
    server.listen(port, "127.0.0.1", () =>
      server.close((error) => (error ? reject(error) : resolve())),
    );
  });
}
test.beforeAll(async () => {
  await availablePort(18789);
  fixture = await mkdtemp(path.join(tmpdir(), "tapepilot-browser-"));
  const env = {
    ...process.env,
    GOCACHE: process.env.GOCACHE || "/tmp/tapepilot-go-cache",
    TAPEPILOT_BROWSER_FIXTURE_DIR: fixture,
    TAPEPILOT_BROWSER_ORIGIN: origin,
  };
  await execute(
    "go",
    [
      "test",
      "./cmd/tapepilot",
      "-run",
      "^TestCreateBrowserFixture$",
      "-count=1",
    ],
    { cwd: repo, env, timeout: 120000 },
  );
  await execute(
    process.execPath,
    [path.join(repo, "web/node_modules/vite/bin/vite.js"), "build"],
    { cwd: path.join(repo, "web"), env, timeout: 120000 },
  );
  // Exercise the native static handler and API on one loopback origin.
  // Stage generated assets outside the checkout, as in build-native.sh.
  const stage = path.join(fixture, "build");
  await mkdir(stage);
  for (const name of ["cmd", "internal", "go.mod", "go.sum"]) {
    await cp(path.join(repo, name), path.join(stage, name), {
      recursive: true,
    });
  }
  await cp(
    path.join(repo, "web/build"),
    path.join(stage, "internal/webui/assets"),
    { recursive: true },
  );
  await execute(
    "go",
    [
      "build",
      "-buildvcs=false",
      "-tags",
      "embedui",
      "-o",
      path.join(fixture, "tapepilot"),
      "./cmd/tapepilot",
    ],
    { cwd: stage, env, timeout: 120000 },
  );
  await mkdir(path.join(fixture, "source/documents"));
  await writeFile(
    path.join(fixture, "source/documents/nested.txt"),
    "Directory browse fixture\n",
  );
  password = (await readFile(path.join(fixture, "password"), "utf8")).trim();
  volume = (await readFile(path.join(fixture, "volume"), "utf8")).trim();
  const backend = spawn(
    path.join(fixture, "tapepilot"),
    ["-config", path.join(fixture, "config.json"), "serve"],
    { cwd: repo, env, stdio: "ignore" },
  );
  children.push(backend);
  await ready(origin, backend);
});
test.afterAll(async () => {
  for (const child of children.reverse()) await stop(child);
  if (
    fixture &&
    (await realpath(fixture)) === fixture &&
    path.basename(fixture).startsWith("tapepilot-browser-") &&
    (await stat(fixture)).isDirectory()
  )
    await rm(fixture, { recursive: true });
});

async function login(page: import("@playwright/test").Page) {
  await page.goto("/");
  await page.getByLabel("Administrator password").fill(password);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Backup status" }),
  ).toBeVisible();
}
async function nav(page: import("@playwright/test").Page, name: string) {
  await page
    .getByRole("navigation", { name: "Main navigation" })
    .getByRole("button", { name, exact: true })
    .click();
}
async function insertCartridge(
  page: import("@playwright/test").Page,
  id: string,
) {
  // Reading drive status briefly owns the simulator lease.
  await expect(
    page.getByRole("button", { name: "Refresh data", exact: true }),
  ).toBeEnabled();
  await page.getByLabel("Cartridge ID", { exact: true }).fill(id);
  const inserted = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      new URL(response.url()).pathname === "/api/v1/drives/simulator/insert",
  );
  await page
    .getByRole("button", { name: "Insert cartridge", exact: true })
    .click();
  expect((await inserted).status()).toBe(200);
  await expect(
    page.getByText("Simulator cartridge inserted.", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("definition").and(page.getByText(id, { exact: true })),
  ).toBeVisible();
}
async function selectedJob(
  page: import("@playwright/test").Page,
  state: string,
) {
  await expect(
    page
      .getByRole("region", { name: "Selected job" })
      .getByRole("status", { name: "Job state" }),
  ).toHaveText(state, { timeout: 30000 });
}
async function planBackup(page: import("@playwright/test").Page) {
  await nav(page, "Backup profiles");
  await page
    .getByRole("button", { name: "Preview backup", exact: true })
    .click();
  await expect(
    page.getByRole("region", { name: "Backup preview" }),
  ).toBeVisible();
}

test.describe.serial("real simulator console", () => {
  test("backup retry, offline search, selective restore and mobile navigation", async ({
    page,
    browserName,
  }) => {
    const errors: string[] = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await login(page);
    await nav(page, "Backup profiles");
    await page
      .getByLabel("Profile name", { exact: true })
      .fill("Browser acceptance");
    await page.getByLabel("Source", { exact: true }).selectOption("sample");
    await page.getByLabel("Target tape", { exact: true }).selectOption(volume);
    await page
      .getByRole("button", { name: "Browse source", exact: true })
      .click();
    await page.getByRole("button", { name: "documents", exact: true }).click();
    await page
      .getByRole("button", { name: "Use this directory", exact: true })
      .click();
    await expect(
      page.getByLabel("Relative subtree", { exact: false }),
    ).toHaveValue("documents");
    await page
      .getByRole("button", { name: "Source parent directory", exact: true })
      .click();
    await page
      .getByRole("button", { name: "Use this directory", exact: true })
      .click();
    await expect(
      page.getByLabel("Relative subtree", { exact: false }),
    ).toHaveValue("");
    await page
      .getByRole("button", { name: "Save profile", exact: true })
      .click();
    await expect(page.getByText("Backup profile saved.")).toBeVisible();
    await page
      .getByRole("button", { name: "Edit profile", exact: true })
      .click();
    await page.getByLabel("Excluded relative paths").fill("unrelated.tmp");
    await page
      .getByRole("button", { name: "Save profile changes", exact: true })
      .click();
    const savedProfiles = await (
      await page.request.get("/api/v1/backup-profiles")
    ).json();
    expect(savedProfiles[0].revision).toBe(2);
    expect(savedProfiles[0].exclusions).toEqual(["unrelated.tmp"]);
    await page
      .getByRole("button", { name: "Preview backup", exact: true })
      .click();
    let firstKey = "";
    let firstJob = "";
    const runPattern = "**/api/v1/backup-profiles/*/run";
    await page.route(runPattern, async (route) => {
      firstKey = route.request().headers()["idempotency-key"] || "";
      const response = await route.fetch();
      const job = await response.json();
      firstJob = job.id;
      await route.abort("failed");
    });
    await page.getByRole("button", { name: "Run backup", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText(
      "server could not be reached",
    );
    await page.unroute(runPattern);
    const retry = page.waitForRequest(
      (request) =>
        request.url().includes("/backup-profiles/") &&
        request.url().endsWith("/run"),
    );
    await page.getByRole("button", { name: "Run backup", exact: true }).click();
    expect((await retry).headers()["idempotency-key"]).toBe(firstKey);
    await selectedJob(page, "succeeded");
    await expect(
      page.getByRole("region", { name: "Selected job" }),
    ).toContainText(firstJob);
    const snapshot = await page.request.get("/api/v1/jobs");
    const rows = await snapshot.json();
    expect(
      rows.filter((job: { kind: string }) => job.kind === "BACKUP"),
    ).toHaveLength(1);
    await nav(page, "Overview");
    await expect(
      page.getByRole("region", { name: "Live backup summary" }),
    ).toContainText("Last verified backup");
    const dashboard = await (
      await page.request.get("/api/v1/dashboard")
    ).json();
    expect(dashboard.last_verified_backup.job_id).toBe(firstJob);
    await nav(page, "Catalog");
    await page.getByLabel("Archived path", { exact: true }).fill("example.txt");
    await page
      .getByRole("button", { name: "Search catalog", exact: true })
      .click();
    await expect(
      page.getByRole("cell", { name: "example.txt", exact: true }),
    ).toBeVisible();
    await page
      .getByText("Filter by tape, source, job or archive date", { exact: true })
      .click();
    await page.getByLabel("Tape label", { exact: true }).fill("absent-tape");
    await page
      .getByRole("button", { name: "Search catalog", exact: true })
      .click();
    await expect(
      page.getByText("No matching paths", { exact: true }),
    ).toBeVisible();
    await page.getByLabel("Tape label", { exact: true }).fill("lab");
    await page
      .getByLabel("Backup or import job UUID", { exact: true })
      .fill(firstJob);
    await page
      .getByLabel("Archive created after", { exact: true })
      .fill("2020-01-01T00:00");
    await page
      .getByLabel("Archive created before", { exact: true })
      .fill("2099-01-01T00:00");
    await page
      .getByRole("button", { name: "Search catalog", exact: true })
      .click();
    await expect(
      page.getByRole("cell", { name: "example.txt", exact: true }),
    ).toBeVisible();
    await page
      .getByRole("button", {
        name: "Open archive for example.txt",
        exact: true,
      })
      .click();
    await page.getByLabel("Restore the full archive").uncheck();
    await page.getByLabel("Select example.txt", { exact: true }).check();
    await page
      .getByRole("button", { name: "Archive root", exact: true })
      .click();
    await page.getByRole("button", { name: "documents", exact: true }).click();
    await expect(
      page.getByRole("cell", { name: "documents/nested.txt", exact: true }),
    ).toBeVisible();
    await expect(
      page.getByText("1 members selected across loaded directories and pages."),
    ).toBeVisible();
    await page
      .getByRole("button", { name: "Parent directory", exact: true })
      .click();
    await expect(
      page.getByLabel("Select example.txt", { exact: true }),
    ).toBeChecked();
    await page.getByLabel("Restore root", { exact: true }).selectOption("out");
    const destination = page.getByLabel("New destination name");
    const preview = page.getByRole("button", {
      name: "Preview restore",
      exact: true,
    });
    await destination.fill("outdated-selection");
    await page.route(
      "**/api/v1/restores/plan",
      async (route) => {
        const response = await route.fetch();
        await destination.fill("browser-selected");
        await route.fulfill({ response });
      },
      { times: 1 },
    );
    await preview.click();
    await expect(preview).toBeEnabled();
    await expect(destination).toHaveValue("browser-selected");
    await expect(
      page.getByRole("region", { name: "Restore preview" }),
    ).toHaveCount(0);
    await page
      .getByRole("button", { name: "Preview restore", exact: true })
      .click();
    await expect(
      page.getByRole("region", { name: "Restore preview" }),
    ).toContainText("out/browser-selected");
    await page.route("**/api/v1/jobs/*/stream", (route) =>
      route.abort("failed"),
    );
    await page
      .getByRole("button", { name: "Run restore", exact: true })
      .click();
    await selectedJob(page, "succeeded");
    const restored = page.getByRole("region", { name: "Selected job" });
    await expect(restored).toContainText("out/browser-selected");
    await expect(restored).toContainText("added by selection expansion");
    await expect(restored).toContainText("Integrity basis");
    await page.unroute("**/api/v1/jobs/*/stream");
    expect(
      await readFile(
        path.join(fixture, "restored/browser-selected/example.txt"),
        "utf8",
      ),
    ).toBe(await readFile(path.join(fixture, "source/example.txt"), "utf8"));

    await expect(
      readFile(path.join(fixture, "restored/browser-selected/another.txt")),
    ).rejects.toThrow();
    await nav(page, "Catalog");
    await page.getByLabel("New destination name").fill("browser-selected");
    await page
      .getByRole("button", { name: "Preview restore", exact: true })
      .click();
    await expect(page.getByRole("alert")).toContainText(
      "fresh destination name",
    );
    await nav(page, "Overview");
    await page.getByRole("link", { name: "Skip to content" }).focus();
    await page.keyboard.press("Enter");
    await expect(page.locator("#main")).toBeFocused();
    await page.evaluate(() => {
      if (document.activeElement instanceof HTMLElement)
        document.activeElement.blur();
    });
    await expect(page.locator(".skip")).not.toBeInViewport();
    if (
      browserName === "chromium" &&
      process.env.TAPEPILOT_UPDATE_DOCS_SCREENSHOT === "1"
    ) {
      await mkdir(path.join(repo, "docs/images"), { recursive: true });
      await page.screenshot({
        path: path.join(repo, "docs/images/simulator-dashboard.png"),
        fullPage: true,
      });
    }
    await page.setViewportSize({ width: 390, height: 844 });
    await nav(page, "Jobs");
    await expect(
      page.getByRole("heading", { name: "Jobs", exact: true }),
    ).toBeVisible();
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= window.innerWidth,
      ),
    ).toBe(true);
    await page.setViewportSize({ width: 1280, height: 900 });
    expect(errors).toEqual([]);
  });
  test("wrong media waits, resumes explicitly, and waiting work can be cancelled", async ({
    page,
  }) => {
    await login(page);
    await nav(page, "Tapes");
    await page.getByLabel("Inventory entry").selectOption(volume);
    await page
      .getByLabel("Barcode (optional)", { exact: false })
      .fill("LAB-BROWSER-001");
    await page.getByRole("button", { name: "Save catalog metadata" }).click();
    await expect(
      page.getByRole("cell", { name: "LAB-BROWSER-001", exact: true }),
    ).toBeVisible();
    const inventorySearch = page.getByLabel("Search inventory");
    await inventorySearch.fill("absent-barcode");
    await page.getByRole("button", { name: "Find tapes" }).click();
    await expect(page.getByText("No tapes match this search.")).toBeVisible();
    await inventorySearch.fill("LAB-BROWSER-001");
    await page.getByRole("button", { name: "Find tapes" }).click();
    await expect(
      page.getByRole("cell", { name: "LAB-BROWSER-001", exact: true }),
    ).toBeVisible();
    await insertCartridge(page, "other");
    await planBackup(page);
    await page.getByRole("button", { name: "Run backup", exact: true }).click();
    await selectedJob(page, "waiting media");
    await nav(page, "Tapes");
    await insertCartridge(page, "lab");
    await nav(page, "Jobs");
    await page
      .getByRole("button", { name: "Recheck selected tape", exact: true })
      .click();
    await selectedJob(page, "succeeded");
    await nav(page, "Tapes");
    await insertCartridge(page, "other");
    await planBackup(page);
    await page.getByRole("button", { name: "Run backup", exact: true }).click();
    await selectedJob(page, "waiting media");
    await page
      .getByRole("button", { name: "Request cancellation", exact: true })
      .click();
    await selectedJob(page, "cancelled");
    await nav(page, "Schedules");
    await page
      .getByLabel("Backup profile", { exact: true })
      .selectOption({ label: "Browser acceptance" });
    await page.getByLabel("Operation", { exact: true }).selectOption("VERIFY");
    await page.getByLabel("IANA timezone").fill("UTC");
    await page
      .getByRole("button", { name: "Save schedule", exact: true })
      .click();
    await expect(page.getByText("Schedule saved.")).toBeVisible();
    await expect(page.getByText(/^Next scheduled slot /)).toBeVisible();
    await expect(
      page.getByText("Last outcome No consumed slot", { exact: true }),
    ).toBeVisible();
    await page
      .getByRole("button", { name: "Pause schedule", exact: true })
      .click();
    await expect(
      page.getByRole("button", { name: "Enable schedule", exact: true }),
    ).toBeVisible();
    await nav(page, "System");
    const audit = page.getByRole("region", { name: "Audit log" });
    await audit.getByRole("button", { name: "Load audit events" }).click();
    await expect(audit.locator("time").first()).toHaveAttribute(
      "datetime",
      /^\d{4}-\d{2}-\d{2}T/,
    );
    await expect(audit).toContainText("admin");
    await expect(
      page.getByRole("region", { name: "Email settings" }),
    ).toContainText("Email delivery is disabled");
    await nav(page, "Alerts");
    const mark = page.getByRole("button", { name: "Mark read", exact: true });
    if (await mark.count()) {
      await mark.first().click();
    }
    await page.getByRole("button", { name: "Sign out", exact: true }).click();
    await expect(
      page.getByRole("heading", { name: "Sign in", exact: true }),
    ).toBeVisible();
  });
  test("changed source failures explain how to recover in the job result", async ({
    page,
  }) => {
    await login(page);
    await nav(page, "Tapes");
    await insertCartridge(page, "lab");
    await planBackup(page);
    await writeFile(
      path.join(fixture, "source/example.txt"),
      "Changed after reviewed preview\n",
    );
    await page.getByRole("button", { name: "Run backup", exact: true }).click();
    await selectedJob(page, "failed");
    await expect(
      page.getByRole("region", { name: "Selected job" }),
    ).toContainText("fresh backup preview");
    await nav(page, "System");
    await page.getByRole("button", { name: "Run doctor", exact: true }).click();
    await expect(
      page.getByRole("region", { name: "Doctor report" }),
    ).toContainText("utility:tar");
    await expect(
      page.getByRole("region", { name: "Doctor report" }),
    ).toContainText("root:source:sample");
    await expect(
      page.getByRole("region", { name: "Doctor report" }),
    ).not.toContainText(fixture);
  });
  test("new failed readback overrides historical verification and blocks restoration", async ({
    page,
  }) => {
    await login(page);
    const response = await page.request.get(
      "/api/v1/archives?volume_id=" + encodeURIComponent(volume) + "&limit=100",
    );
    const beforeRows = (await response.json()) as Archive[];
    const before = beforeRows.find((row) => row.data_file_index === 1);
    expect(before?.integrity).toBe("VERIFIED");
    if (!before) throw Error("Verified synthetic baseline archive is missing");
    const historical = before.verified_at || "";
    expect(historical).not.toBe("");
    await nav(page, "Catalog");
    await page.getByLabel("Archive", { exact: true }).selectOption(before.id);
    await expect(
      page.getByText("Last successful verification (historical)", {
        exact: false,
      }),
    ).toBeVisible();
    await page.getByLabel("New destination name").fill("integrity-blocked");
    await page
      .getByRole("button", { name: "Preview restore", exact: true })
      .click();
    await expect(
      page.getByRole("region", { name: "Restore preview" }),
    ).toBeVisible();
    const tapeFile = path.join(fixture, "state/simulator/lab/000001.tar");
    const raw = await readFile(tapeFile);
    let changed = false;
    for (let offset = 0; offset + 512 <= raw.length;) {
      const header = raw.subarray(offset, offset + 512);
      if (header.every((value) => value === 0)) break;
      const size = Number.parseInt(
        header.subarray(124, 136).toString("ascii").replace(/\0/g, "").trim() ||
          "0",
        8,
      );
      if (!Number.isSafeInteger(size) || size < 0)
        throw Error("Synthetic fixture has unsupported raw TAR size");
      if ((header[156] === 0 || header[156] === 48) && size > 0) {
        raw[offset + 512] = (raw[offset + 512] ?? 0) ^ 1;
        changed = true;
        break;
      }
      offset += 512 + Math.ceil(size / 512) * 512;
    }
    expect(changed).toBe(true);
    await writeFile(tapeFile, raw);
    await page
      .getByRole("button", { name: "Verify tape read-only", exact: true })
      .click();
    await selectedJob(page, "recovery required");
    await nav(page, "Catalog");
    await page
      .getByRole("button", { name: "Refresh data", exact: true })
      .click();
    await expect(page.getByRole("alert")).toContainText(
      "Current integrity is failed",
    );
    await expect(
      page.getByRole("button", { name: "Preview restore", exact: true }),
    ).toBeDisabled();
    await expect(
      page.getByRole("button", { name: "Run restore", exact: true }),
    ).toHaveCount(0);
    await expect(
      page.getByRole("region", { name: "Restore preview" }),
    ).toHaveCount(0);
    await expect(page.locator("time[datetime]:visible")).toHaveAttribute(
      "datetime",
      historical,
    );
    const afterResponse = await page.request.get(
      "/api/v1/archives/" + encodeURIComponent(before.id),
    );
    const after = (await afterResponse.json()) as Archive;
    expect(after.integrity).toBe("FAILED");
    expect(after.verified_at).toBe(historical);
    const allResponse = await page.request.get("/api/v1/archives?limit=100");
    const allRows = (await allResponse.json()) as Archive[];
    await nav(page, "Overview");
    await expect(
      page
        .getByText("Verified archives in view", { exact: true })
        .locator("..")
        .locator("strong"),
    ).toHaveText(
      String(allRows.filter((row) => row.integrity === "VERIFIED").length),
    );
  });
  test("job history loads older pages and filters on the server", async ({
    page,
  }) => {
    const newest = {
      id: "00000000-0000-4000-8000-000000000001",
      kind: "INSPECT",
      state: "SUCCEEDED",
      phase: "complete",
      volume_id: "",
      created_at: "2026-11-25T12:00:00Z",
    };
    const older = {
      ...newest,
      id: "00000000-0000-4000-8000-000000000002",
      kind: "REWIND",
      state: "FAILED",
      created_at: "2026-11-24T12:00:00Z",
    };
    const queries: URLSearchParams[] = [];
    // Backend keyset semantics have SQLite/API tests. These isolated responses
    // verify the browser follows the cursor and requests the chosen state.
    await page.route("**/api/v1/jobs*", async (route) => {
      const url = new URL(route.request().url());
      if (url.pathname !== "/api/v1/jobs") {
        await route.continue();
        return;
      }
      queries.push(url.searchParams);
      const filtered = url.searchParams.get("state") === "FAILED";
      const next = url.searchParams.get("cursor") === "older-page";
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        headers: !filtered && !next ? { "X-Next-Cursor": "older-page" } : {},
        body: JSON.stringify(filtered || next ? [older] : [newest]),
      });
    });
    await login(page);
    await nav(page, "Jobs");
    const history = page.getByRole("region", {
      name: "Job history",
      exact: true,
    });
    await expect(
      history.getByRole("heading", { name: "inspect", exact: true }),
    ).toBeVisible();
    await history
      .getByRole("button", { name: "Load older jobs", exact: true })
      .click();
    await expect(
      history.getByRole("heading", { name: "rewind", exact: true }),
    ).toBeVisible();
    expect(queries.some((query) => query.get("cursor") === "older-page")).toBe(
      true,
    );
    await history.getByLabel("State", { exact: true }).selectOption("FAILED");
    await expect(
      history.getByRole("heading", { name: "inspect", exact: true }),
    ).toHaveCount(0);
    await expect(
      history.getByRole("heading", { name: "rewind", exact: true }),
    ).toBeVisible();
    await expect(
      history.getByRole("button", { name: "Load older jobs", exact: true }),
    ).toHaveCount(0);
    expect(
      queries.some(
        (query) => query.get("state") === "FAILED" && !query.has("cursor"),
      ),
    ).toBe(true);
  });
});
