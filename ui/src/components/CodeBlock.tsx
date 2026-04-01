import { useState } from 'react'
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter'
import { oneDark } from 'react-syntax-highlighter/dist/esm/styles/prism'
import { Copy, Check, Terminal } from 'lucide-react'

interface CodeBlockProps {
  language: string
  value: string
}

// Language display names
const languageNames: Record<string, string> = {
  js: 'JavaScript',
  jsx: 'JSX',
  ts: 'TypeScript',
  tsx: 'TSX',
  py: 'Python',
  python: 'Python',
  go: 'Go',
  rust: 'Rust',
  rs: 'Rust',
  cpp: 'C++',
  c: 'C',
  java: 'Java',
  rb: 'Ruby',
  ruby: 'Ruby',
  php: 'PHP',
  swift: 'Swift',
  kt: 'Kotlin',
  kotlin: 'Kotlin',
  scala: 'Scala',
  sql: 'SQL',
  html: 'HTML',
  css: 'CSS',
  scss: 'SCSS',
  less: 'LESS',
  json: 'JSON',
  yaml: 'YAML',
  yml: 'YAML',
  xml: 'XML',
  md: 'Markdown',
  markdown: 'Markdown',
  bash: 'Bash',
  sh: 'Shell',
  shell: 'Shell',
  zsh: 'Zsh',
  powershell: 'PowerShell',
  ps1: 'PowerShell',
  dockerfile: 'Dockerfile',
  docker: 'Docker',
  toml: 'TOML',
  ini: 'INI',
  graphql: 'GraphQL',
  r: 'R',
  lua: 'Lua',
  dart: 'Dart',
  elixir: 'Elixir',
  ex: 'Elixir',
  haskell: 'Haskell',
  hs: 'Haskell',
  clojure: 'Clojure',
  clj: 'Clojure',
  csharp: 'C#',
  cs: 'C#',
  fsharp: 'F#',
  fs: 'F#',
  vim: 'Vim',
  diff: 'Diff',
  plaintext: 'Plain Text',
  text: 'Plain Text',
  txt: 'Plain Text',
}

function getLanguageDisplayName(lang: string): string {
  return languageNames[lang.toLowerCase()] || lang.toUpperCase()
}

export default function CodeBlock({ language, value }: CodeBlockProps) {
  const [copied, setCopied] = useState(false)

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch {
      // Fallback for older browsers
      const textArea = document.createElement('textarea')
      textArea.value = value
      document.body.appendChild(textArea)
      textArea.select()
      document.execCommand('copy')
      document.body.removeChild(textArea)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    }
  }

  // Custom theme overrides for better integration
  const customStyle: React.CSSProperties = {
    margin: 0,
    borderRadius: '0 0 0.75rem 0.75rem',
    fontSize: '0.8125rem',
    lineHeight: '1.6',
    padding: '1rem 1.25rem',
  }

  return (
    <div className="code-block-wrapper group/code my-3 rounded-xl overflow-hidden border border-white/[0.06] shadow-lg">
      {/* Header bar */}
      <div className="code-block-header flex items-center justify-between px-4 py-2 bg-[#1e1e2e] border-b border-white/[0.06]">
        <div className="flex items-center gap-2">
          <Terminal size={13} className="text-[#89b4fa] opacity-80" />
          <span className="text-xs font-medium text-[#cdd6f4]/70 tracking-wide">
            {language ? getLanguageDisplayName(language) : 'Code'}
          </span>
        </div>
        <button
          onClick={handleCopy}
          className={`flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-medium transition-all duration-200 ${
            copied
              ? 'bg-emerald-500/15 text-emerald-400'
              : 'text-[#cdd6f4]/50 hover:text-[#cdd6f4]/90 hover:bg-white/[0.06]'
          }`}
          title="Copy code"
        >
          {copied ? (
            <>
              <Check size={13} />
              <span>Copied!</span>
            </>
          ) : (
            <>
              <Copy size={13} />
              <span>Copy</span>
            </>
          )}
        </button>
      </div>

      {/* Code content */}
      <SyntaxHighlighter
        language={language || 'text'}
        style={oneDark}
        customStyle={customStyle}
        showLineNumbers={value.split('\n').length > 3}
        lineNumberStyle={{
          minWidth: '2.5em',
          paddingRight: '1em',
          color: 'rgba(205, 214, 244, 0.2)',
          fontSize: '0.75rem',
          userSelect: 'none',
        }}
        wrapLines
        wrapLongLines
      >
        {value}
      </SyntaxHighlighter>
    </div>
  )
}

// Inline code component
export function InlineCode({ children }: { children: React.ReactNode }) {
  return (
    <code className="inline-code px-1.5 py-0.5 rounded-md bg-[#1e1e2e]/80 text-[#f38ba8] text-[0.85em] font-mono border border-white/[0.06]">
      {children}
    </code>
  )
}
