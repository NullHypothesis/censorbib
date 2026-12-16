package main

import (
	"bytes"
	"html/template"
	"log"
	"time"
)

const headerTemplate = `
<!DOCTYPE html>
<html lang="en">

<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="color-scheme" content="light dark">
  <title>The Internet censorship bibliography</title>
  <link rel="icon" href="assets/favicon-32.png"  sizes="32x32">
  <link rel="icon" href="assets/favicon-128.png" sizes="128x128">
  <link rel="icon" href="assets/favicon-180.png" sizes="180x180">
  <link rel="icon" href="assets/favicon-192.png" sizes="192x192">
  <style>
  :root {
    color-scheme: light dark;
    --page: #f1f3f5;
    --surface: #ffffff;
    --text: #222;
    --muted: #5c6670;
    --border: #d8dde3;
    --shadow: 0 1px 3px rgba(15, 23, 42, 0.08), 0 1px 2px rgba(15, 23, 42, 0.04);
    --dialog-shadow: 0 12px 32px rgba(15, 23, 42, 0.22);
    --link: #0b61a4;
    --visited: #033e6b;
    --highlight: #ffb772;
    --mark-text: #222;
    --input: #fff;
    --input-border: #c5ccd4;
    --row-hover: #f8f9fa;
    --divider: rgba(15, 23, 42, 0.08);
    --year-header-bg: #f8f9fa;
    --button-primary-text: #ffffff;
  }
  @media (prefers-color-scheme: dark) {
    :root {
      --page: #13181e;
      --surface: #1d242d;
      --text: #e7e5df;
      --muted: #aab3be;
      --border: #303a47;
      --shadow: 0 2px 8px rgba(0, 0, 0, 0.32), 0 1px 2px rgba(0, 0, 0, 0.2);
      --dialog-shadow: 0 16px 40px rgba(0, 0, 0, 0.55);
      --link: #91c5ed;
      --visited: #c4b2df;
      --highlight: #493a28;
      --mark-text: #f5dfb8;
      --input: #161c24;
      --input-border: #3d4958;
      --row-hover: rgba(255, 255, 255, 0.04);
      --divider: rgba(255, 255, 255, 0.07);
      --year-header-bg: rgba(255, 255, 255, 0.03);
      --button-primary-text: #13181e;
    }
    .icon,
    .top-icon {
      filter: invert(88%);
    }
  }
  body {
    font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
    line-height: 1.45;
    background: var(--page);
    color: var(--text);
    margin: 1em auto;
    max-width: 1000px;
  }
  h1 {
    margin: 0;
    font-size: 1.85em;
    line-height: 1.2;
    letter-spacing: -0.015em;
    color: #f3f5f7;
  }
  .year-group {
    margin: 1em 0;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface);
    box-shadow: var(--shadow);
    overflow: hidden;
  }
  .year-group:first-child {
    margin-top: 0;
  }
  .year-group[hidden] {
    display: none;
  }
  .year-header {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    padding: 0.6em 1em;
    background: var(--year-header-bg);
    border-bottom: 1px solid var(--border);
  }
  .year-heading {
    margin: 0;
    font-size: 1.05em;
    font-weight: 600;
    letter-spacing: 0.02em;
    color: var(--text);
  }
  .year-count {
    font-size: 0.85em;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }
  ul.paper-list {
    margin: 0;
    padding: 0;
    list-style-type: none; /* Disable bullet points */
  }
  a:link {
    color: var(--link);
    text-decoration: none;
  }
  a:visited {
    color: var(--visited);
    text-decoration: none;
  }
  a:hover {
    text-decoration: underline;
  }
  p {
    margin: 0px;
  }
  #container {
    margin: 1em;
  }
  .author {
    color: var(--muted);
    font-size: 0.92em;
    line-height: 1.4;
  }
  .venue {
    font-style: italic;
  }
  .paper-entry {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    column-gap: 1em;
    row-gap: 0.15em;
    margin: 0;
    padding: 0.7em 1em;
    border-bottom: 1px solid var(--divider);
    scroll-margin-top: 5.5em;
    transition: background-color 0.15s ease;
  }
  .paper-entry:last-child {
    border-bottom: none;
  }
  .paper-entry:hover {
    background-color: var(--row-hover);
  }
  .paper-entry > :not(.icons) {
    grid-column: 1;
  }
  .paper-entry[hidden] {
    display: none;
  }
  .paper {
    min-width: 0;
    overflow-wrap: anywhere;
    font-weight: 600;
    line-height: 1.35;
  }
  .other {
    color: var(--muted);
    font-size: 0.88em;
    line-height: 1.4;
  }
  #container mark {
    color: var(--mark-text);
    background: var(--highlight);
    border-radius: 2px;
    padding: 0 0.1em;
  }
  #footer {
    margin: 1.5em 1em 2em;
    text-align: center;
    font-size: 0.88em;
    color: var(--muted);
  }
  .icon {
    height: 1em;
    width: 1em;
    display: block;
    opacity: 0.62;
    transition: opacity 0.18s ease;
  }
  .icons a {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0.45em;
    border-radius: 6px;
    line-height: 0;
    transition: background-color 0.18s ease;
  }
  .icons a:hover {
    background-color: var(--highlight);
    text-decoration: none;
  }
  .icons a:hover .icon,
  .icons a:focus-visible .icon {
    opacity: 1;
  }
  a:focus-visible,
  input:focus-visible,
  button:focus-visible {
    outline: 2px solid var(--link);
    outline-offset: 2px;
  }
  .icons {
    grid-column: 2;
    grid-row: 1 / span 3;
    align-self: center;
    display: inline-flex;
    align-items: center;
    gap: 0.15em;
  }
  .top-icon {
    height: 1em;
    width: 1em;
    flex-shrink: 0;
    opacity: 0.75;
  }
  .menu-item {
    display: flex;
    align-items: center;
    gap: 0.5em;
  }
  .url {
    font-family: monospace;
    font-size: 12px;
  }
  .paper-entry:target {
    background-color: var(--highlight);
  }
  #header {
    margin: 1em;
    gap: 1em;
  }
  #left-header {
    flex: 4;
    background: var(--surface);
  }
  #left-header > .flex-row {
    flex: 1;
  }
  #right-header {
    flex: 1;
    display: flex;
    flex-direction: column;
    background: #2b3036 url('assets/research-power-tools-cover.jpg') center top / cover no-repeat;
  }
  #right-header > .flex-column {
    flex: 1;
  }
  .round-shadow {
    border-radius: 10px;
    border: 1px solid var(--border);
    box-shadow: var(--shadow);
    overflow: hidden; /* For child elements to inherit rounded corners. */
  }
  .flex-row {
    display: flex;
  }
  .flex-column {
    display: flex;
    flex-direction: column;
  }
  #title-box {
    display: flex;
    align-items: center;
    padding: 1.25em 11em 1.25em 1.25em;
    background: #2b3036 url('assets/open-access.svg') right 1.25em center / 145px no-repeat;
  }
  #censorbib-description {
    font-size: 1em;
    line-height: 1.55;
    text-align: left;
    padding: 1.1em 1.25em;
    flex: 5;
  }
  #censorbib-links {
    padding: 1.1em 1.25em;
    flex: 2;
    font-size: 0.9em;
    border-left: 1px solid var(--divider);
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 0.55em;
  }
  #book-info {
    text-align: center;
    font-size: 0.88em;
    line-height: 1.4;
    padding: 0.65em 0.75em;
    background: #2b3036;
    color: #f3f5f7;
  }
  #book-info > a:link,
  #book-info > a:visited {
    color: #efa5bd;
  }
  #search-form {
    position: sticky;
    top: 0.5em;
    z-index: 10;
    display: flex;
    align-items: center;
    gap: 0.75em;
    margin: 1em;
    padding: 0.75em 1em;
    background: var(--surface);
    border-radius: 10px;
    border: 1px solid var(--border);
    box-shadow: var(--shadow);
  }
  #search-form label {
    font-weight: 600;
  }
  #search-input {
    flex: 1;
    min-width: 0;
    font: inherit;
    padding: 0.5em 0.75em;
    border: 1px solid var(--input-border);
    border-radius: 6px;
    background: var(--input);
    color: var(--text);
  }
  #result-count {
    font-size: 0.9em;
    color: var(--muted);
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  #no-results {
    margin: 1em;
    padding: 1em;
    text-align: center;
    color: var(--muted);
    background: var(--surface);
    border-radius: 10px;
    border: 1px solid var(--border);
    box-shadow: var(--shadow);
  }
  #bibtex-modal {
    position: fixed;
    inset: 0;
    z-index: 100;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    padding: 8vh 1em 1em;
  }
  #bibtex-modal[hidden] {
    display: none;
  }
  #bibtex-backdrop {
    position: absolute;
    inset: 0;
    background: rgba(0, 0, 0, 0.55);
    backdrop-filter: blur(2px);
  }
  #bibtex-dialog {
    position: relative;
    width: min(760px, calc(100vw - 2em));
    max-height: calc(100vh - 12vh);
    display: flex;
    flex-direction: column;
    background: var(--surface);
    border-radius: 10px;
    border: 1px solid var(--border);
    box-shadow: var(--dialog-shadow);
    overflow: hidden;
  }
  #bibtex-dialog header {
    display: flex;
    align-items: center;
    gap: 0.5em;
    padding: 0.75em 1em;
    border-bottom: 1px solid var(--border);
  }
  #bibtex-title {
    flex: 1;
    margin: 0;
    color: var(--text);
    font-size: 1.05em;
    font-weight: 600;
  }
  #bibtex-copy-status {
    font-size: 0.85em;
    color: var(--muted);
    min-width: 4.5em;
    text-align: right;
  }
  #bibtex-dialog button {
    font: inherit;
    font-size: 0.88em;
    font-weight: 500;
    padding: 0.4em 0.85em;
    border-radius: 6px;
    border: 1px solid var(--input-border);
    background: var(--input);
    color: var(--text);
    cursor: pointer;
    transition: background-color 0.15s ease, border-color 0.15s ease, opacity 0.15s ease;
  }
  #bibtex-dialog button:hover {
    background: var(--row-hover);
    border-color: var(--muted);
  }
  #bibtex-dialog #bibtex-copy {
    background: var(--link);
    border-color: var(--link);
    color: var(--button-primary-text);
  }
  #bibtex-dialog #bibtex-copy:hover {
    background: var(--link);
    border-color: var(--link);
    opacity: 0.9;
  }
  #bibtex-content {
    margin: 0;
    padding: 1.1em 1.25em;
    overflow: auto;
    white-space: pre-wrap;
    tab-size: 2;
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace;
    font-size: 0.88em;
    line-height: 1.5;
    background: var(--input);
    color: var(--text);
  }
  @media (max-width: 720px) {
    .paper-entry {
      grid-template-columns: minmax(0, 1fr);
      scroll-margin-top: 1em;
    }
    .icons {
      grid-column: 1;
      grid-row: 4;
      align-self: start;
      margin-top: 0.25em;
      flex-wrap: wrap;
      max-width: 100%;
    }
    #header,
    .flex-row {
      flex-direction: column;
    }
    h1 {
      font-size: 1.45em;
    }
    #title-box {
      padding: 1em 8.5em 1em 1.25em;
      background-position: right 1em center;
      background-size: 110px;
    }
    #censorbib-links {
      border-left: none;
      border-top: 1px solid var(--divider);
      flex-direction: row;
      flex-wrap: wrap;
      justify-content: flex-start;
      gap: 0.65em 1.25em;
    }
    #right-header {
      min-height: 260px;
    }
    #search-form {
      position: static;
      align-items: stretch;
      flex-direction: column;
    }
    #result-count {
      white-space: normal;
    }
  }
  @media (max-width: 480px) {
    #title-box {
      padding-right: 1.25em;
      background-image: none;
    }
  }
  </style>
</head>

<body>

  <div id="header" class="flex-row">

    <div id="left-header" class="flex-column round-shadow">

      <div id="title-box">
        <h1>Selected Research Papers<br>in Internet Censorship</h1>
      </div>

      <div class="flex-row">

        <div id="censorbib-description">
          CensorBib is an archive of selected academic research papers on
          Internet censorship.  If you think I missed a paper,
          <a href="https://github.com/NullHypothesis/censorbib">make a pull request</a>.
          Finally, the
          <a href="https://github.com/net4people/bbs/issues">net4people/bbs forum</a>
          has reading groups for many of the papers listed below.
        </div> <!-- censorbib-description -->

        <div id="censorbib-links">
          <div class="menu-item">
            <img class="top-icon" src="assets/code-icon.svg" alt="source code icon">
            <a href="https://github.com/NullHypothesis/censorbib">CensorBib code</a>
          </div>
          <div class="menu-item">
            <img class="top-icon" src="assets/update-icon.svg" alt="update icon">
            <a href="https://github.com/NullHypothesis/censorbib/commits/master">Updated: {{.Date}}</a>
          </div>
        </div> <!-- censorbib-links -->

      </div>

    </div> <!-- left-header -->

    <div id="right-header" class="round-shadow">

      <div class="flex-column" style="height: 100%">
        <div style="flex: 1 1 auto">
        </div>

        <div id="book-info" style="flex: 0 1 auto">
          Are you a researcher? You may like my book
          <a href="http://research-power-tools.com">Research Power Tools</a>.
        </div>
      </div>

    </div> <!-- right-header -->

  </div>`

var headerTmpl = template.Must(template.New("header").Parse(headerTemplate))

func header() string {
	i := struct {
		Date string
	}{
		Date: time.Now().UTC().Format(time.DateOnly),
	}
	buf := new(bytes.Buffer)
	if err := headerTmpl.Execute(buf, i); err != nil {
		log.Fatalf("Error executing template: %v", err)
	}
	return buf.String()
}
