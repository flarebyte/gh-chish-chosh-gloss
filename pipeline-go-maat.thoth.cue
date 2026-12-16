{
  configVersion: "1"
  action: "input-pipeline"

  discovery: {
    root: "."
  }

  errors: {
    mode: "keep-going"
    embedErrors: true
  }

  filter: {
    inline: """
      return thoth.ends_with(locator, ".go")
        and not thoth.ends_with(locator, "_test.go")
      """
  }

  map: {
    inline: """
      return {
        language = "go",
      }
      """
  }

  shell: {
    enabled: true
    decodeJsonStdout: true
    // Keep the locator in a positional argument, outside shell source.
    program: "sh"
    workingDir: "."
    argsTemplate: [
      "-c",
      "exec npx --yes maat-ostraca@0.9.0 analyse --in=\"$1\" --rules import_files_list,function_map,method_map --language go --json",
      "thoth-maat", "{locator}",
    ]
  }

  postMap: {
    inline: """
      local rules = shell and shell.json and shell.json.rules or {}
      local methods = thoth.sort_keys(rules.method_map or {})
      return {
        meta = {
          language = mapped and mapped.language or "go",
          import_files_list = rules.import_files_list or {},
          function_list = thoth.sort_keys(rules.function_map or {}),
          method_list = #methods > 0 and methods or nil,
        },
      }
      """
  }

  persistMeta: {
    enabled: true
    outDir: "./thoth-meta/go"
  }

  output: {
    out: "./temp/pipeline-go-maat.json"
    pretty: true
    lines: false
  }

  ui: {
    progress: true
    progressIntervalMs: 250
  }
}
