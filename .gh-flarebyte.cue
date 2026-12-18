package ghflarebyte

project: {
  org: "flarebyte"
  repo: "gh-chish-chosh-gloss"
}

sync: { mode: "push" }

repository: {
  description: "CLI for a glossary that would be an impossible madness to build"
  defaultBranch: "main"
  visibility: "public"
  homepage: "https://github.com/flarebyte/gh-chish-chosh-gloss"
  template: false
  // The PR workflow must publish the CI passed check before applying these rules.
  branchProtection: {
    enabled: true
    allowAdminCIBypass: false
  }
  features: {
    mergeCommit:         false
    rebaseMerge:         false
    squashMerge:         true
    deleteBranchOnMerge: true
  }
  topics: ["go", "cli", "glossary", "flarebyte-tooling", "status-design"]
  labels: [
    {name: "bug", color: "d73a4a", description: "Something isn't working"},
    {name: "documentation", color: "0075ca", description: "Improvements or additions to documentation"},
    {name: "duplicate", color: "cfd3d7", description: "This issue or pull request already exists"},
    {name: "enhancement", color: "a2eeef", description: "New feature or request"},
    {name: "good first issue", color: "7057ff", description: "Good for newcomers"},
    {name: "help wanted", color: "008672", description: "Extra attention is needed"},
    {name: "invalid", color: "e4e669", description: "This doesn't seem right"},
    {name: "question", color: "d876e3", description: "Further information is requested"},
    {name: "wontfix", color: "ffffff", description: "This will not be worked on"},
  ]
}

devOutput: { color: "auto", style: "summary", showPassed: true }

coverage: {}

e2e: {
  runtime: "python3"
  root: "e2e"
}

build: {
  language: "go"
  mode: "binary"
  mainPackage: "./cmd/gloss"
  outputDir: "build"
  checksumFile: "build/checksums.txt"
  targets: ["linux-amd64", "darwin-arm64"]
}

release: {
  version: "0.2.0"
  tagPrefix: "v"
  notesMode: "generate-notes"
  includeArtifacts: true
  artifactDir: "build"
  includeChecksums: true
}
