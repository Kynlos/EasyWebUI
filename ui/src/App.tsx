import { useState, useEffect } from 'react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import remarkMath from 'remark-math'
import rehypeKatex from 'rehype-katex'
import 'katex/dist/katex.min.css'
import CodeBlock, { InlineCode } from './components/CodeBlock'
import { Send, Bot, User, Menu, Plus, Settings, X, ChevronDown, TerminalSquare, Mic, Video, Image as ImageIcon, Wrench, Globe, BookOpen, CheckCircle2, XCircle } from 'lucide-react'
import { useTranslation } from 'react-i18next'

interface Message {
  id?: string
  role: 'user' | 'assistant' | 'system'
  content: string
  model?: string
}

interface Chat {
  id: string
  title: string
  updated_at: string
}

function App() {
  const [messages, setMessages] = useState<Message[]>([])
  const [input, setInput] = useState('')
  const [isSidebarOpen, setIsSidebarOpen] = useState(true)
  const [isSettingsOpen, setIsSettingsOpen] = useState(false)
  const [settingsTab, setSettingsTab] = useState('general')
  const [selectedModel, setSelectedModel] = useState(() => {
    return localStorage.getItem('selectedModel') || 'llama3:latest'
  })
  const [selectedProvider, setSelectedProvider] = useState(() => {
    return localStorage.getItem('selectedProvider') || 'ollama'
  })
  const [isModelDropdownOpen, setIsModelDropdownOpen] = useState(false)
  const [theme, setTheme] = useState<'light' | 'dark' | 'system'>(() => {
    return (localStorage.getItem('theme') as 'light' | 'dark' | 'system') || 'system'
  })
  const [chats, setChats] = useState<Chat[]>([])
  const [currentChatId, setCurrentChatId] = useState<string | null>(null)
  const [temperature, setTemperature] = useState(0.7)
  const [topP, setTopP] = useState(0.9)
  const [isAgenticMode, setIsAgenticMode] = useState(false)
  const [isAgentWorking, setIsAgentWorking] = useState(false)
  const [isVoiceCallActive, setIsVoiceCallActive] = useState(false)
  const [isVideoCallActive, setIsVideoCallActive] = useState(false)
  const [isImageGenModalOpen, setIsImageGenModalOpen] = useState(false)
  const [isModelBuilderOpen, setIsModelBuilderOpen] = useState(false)
  const [expandedProviders, setExpandedProviders] = useState<Record<string, boolean>>({
    ollama: false,
    openai: false,
    anthropic: false,
    google: false,
    groq: false
  })
  const [availableModels, setAvailableModels] = useState<Record<string, string[]>>({
    ollama: [],
    openai: [],
    anthropic: [],
    google: [],
    groq: []
  })
  const [providerSettings, setProviderSettings] = useState<Record<string, string>>(() => {
    const saved = localStorage.getItem('providerSettings')
    return saved ? JSON.parse(saved) : {
      ollama_url: 'http://localhost:11434',
      ollama_model: 'llama3:latest',
      openai_url: 'https://api.openai.com/v1',
      openai_api_key: '',
      openai_model: 'gpt-4-turbo',
      anthropic_url: 'https://api.anthropic.com/v1',
      anthropic_api_key: '',
      anthropic_model: 'claude-3-opus-20240229',
      google_api_key: '',
      google_model: 'gemini-1.5-pro-latest',
      groq_url: 'https://api.groq.com/openai/v1',
      groq_api_key: '',
      groq_model: 'llama3-70b-8192'
    }
  })
  const { t, i18n } = useTranslation()

  useEffect(() => {
    localStorage.setItem('providerSettings', JSON.stringify(providerSettings))

    // Also save to backend
    const saveSettingsToBackend = async () => {
      try {
        const settingsArray = Object.entries(providerSettings).map(([key, value]) => ({
          key,
          value
        }))

        await fetch('/api/settings', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(settingsArray)
        })
      } catch (err) {
        console.error("Failed to save settings to backend", err)
      }
    }

    // Debounce the save to avoid spamming the API
    const timeoutId = setTimeout(saveSettingsToBackend, 1000)
    return () => clearTimeout(timeoutId)
  }, [providerSettings])

  const updateProviderSetting = (key: string, value: string) => {
    setProviderSettings(prev => ({ ...prev, [key]: value }))
  }

  useEffect(() => {
    localStorage.setItem('selectedModel', selectedModel)
    localStorage.setItem('selectedProvider', selectedProvider)
  }, [selectedModel, selectedProvider])

  // Fetch available models when settings change
  useEffect(() => {
    const fetchModels = async () => {
      try {
        const res = await fetch('/api/models', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(providerSettings)
        })
        if (res.ok) {
          const data = await res.json()
          setAvailableModels(data)
        }
      } catch (err) {
        console.error("Failed to fetch models", err)
      }
    }

    // Debounce the fetch to avoid spamming the API while typing
    const timeoutId = setTimeout(fetchModels, 1000)
    return () => clearTimeout(timeoutId)
  }, [
    providerSettings.ollama_url,
    providerSettings.openai_url, providerSettings.openai_api_key,
    providerSettings.anthropic_url, providerSettings.anthropic_api_key,
    providerSettings.google_url, providerSettings.google_api_key,
    providerSettings.groq_url, providerSettings.groq_api_key
  ])

  const toggleProvider = (provider: string) => {
    setExpandedProviders(prev => ({ ...prev, [provider]: !prev[provider] }))
  }

  useEffect(() => {
    const root = window.document.documentElement
    root.classList.remove('light', 'dark')

    if (theme === 'system') {
      const systemTheme = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
      root.classList.add(systemTheme)
    } else {
      root.classList.add(theme)
    }
    localStorage.setItem('theme', theme)
  }, [theme])

  // Fetch chats on load
  useEffect(() => {
    fetch('/api/chats')
      .then(res => {
        if (!res.ok) throw new Error(`HTTP error! status: ${res.status}`);
        return res.text();
      })
      .then(text => {
        if (!text) return;
        try {
          const data = JSON.parse(text);
          if (Array.isArray(data)) {
            setChats(data)
          }
        } catch (e) {
          console.error("Failed to parse chats JSON:", e, text);
        }
      })
      .catch(err => console.error("Failed to fetch chats", err))
  }, [])

  // Fetch messages when chat changes
  useEffect(() => {
    if (currentChatId) {
      fetch(`/api/chats/${currentChatId}/messages`)
        .then(res => {
          if (!res.ok) throw new Error(`HTTP error! status: ${res.status}`);
          return res.text();
        })
        .then(text => {
          if (!text) return;
          try {
            const data = JSON.parse(text);
            if (Array.isArray(data)) {
              setMessages(data)
            }
          } catch (e) {
            console.error("Failed to parse messages JSON:", e, text);
          }
        })
        .catch(err => console.error("Failed to fetch messages", err))
    } else {
      setMessages([{ role: 'assistant', content: t('welcome') }])
    }
  }, [currentChatId, t])

  const createNewChat = async (initialMessage: string) => {
    try {
      const res = await fetch('/api/chats', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ title: initialMessage.substring(0, 30) + '...' })
      })
      const chat = await res.json()
      setChats([chat, ...chats])
      setCurrentChatId(chat.id)
      return chat.id
    } catch (err) {
      console.error("Failed to create chat", err)
      return null
    }
  }

  const saveMessage = async (chatId: string, msg: Message) => {
    try {
      await fetch(`/api/chats/${chatId}/messages`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(msg)
      })
    } catch (err) {
      console.error("Failed to save message", err)
    }
  }

  const handleSend = async () => {
    if (!input.trim()) return

    const userMsg: Message = { role: 'user', content: input }
    const newMessages = [...messages, userMsg]
    setMessages(newMessages)
    setInput('')

    let chatId = currentChatId
    if (!chatId) {
      chatId = await createNewChat(input)
    }

    if (chatId) {
      if (isAgenticMode) {
        await saveMessage(chatId, userMsg)
        setIsAgentWorking(true)
        try {
          const res = await fetch('/api/agent/task', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ task: userMsg.content, model: selectedModel })
          })
          const data = await res.json()

          const assistantMsg: Message = {
            role: 'assistant',
            content: data.error ? `**Agent Error:**\n${data.error}` : `**Agent Workflow Completed:**\n\n${data.result}`,
            model: selectedModel
          }
          setMessages(prev => [...prev, assistantMsg])
          await saveMessage(chatId!, assistantMsg)
        } catch (err) {
          console.error("Agent task failed", err)
        } finally {
          setIsAgentWorking(false)
        }
      } else {
        try {
          // Send request to backend to get LLM response
          // The backend will save the user message and the assistant message
          const res = await fetch(`/api/chats/${chatId}/messages`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              role: 'user',
              content: userMsg.content,
              model: selectedModel,
              provider: selectedProvider
            })
          })

          if (res.ok) {
            const assistantMsg = await res.json()
            setMessages(prev => [...prev, assistantMsg])
          } else {
            const errorText = await res.text()
            console.error("Failed to get response from backend:", errorText)
            const errorMsg: Message = {
              role: 'assistant',
              content: `**Error:** Failed to get response from backend.\n\n${errorText}`,
              model: selectedModel
            }
            setMessages(prev => [...prev, errorMsg])
          }
        } catch (err) {
          console.error("Error sending message", err)
          const errorMsg: Message = {
            role: 'assistant',
            content: `**Error:** Failed to send message.\n\n${err}`,
            model: selectedModel
          }
          setMessages(prev => [...prev, errorMsg])
        }
      }
    }
  }

  const handleEditMessage = async (index: number, newContent: string) => {
    if (!currentChatId) return;

    // Create a new branch by truncating messages after the edited one
    const newMessages = messages.slice(0, index);
    const editedMsg: Message = { role: 'user', content: newContent };
    newMessages.push(editedMsg);

    setMessages(newMessages);

    // In a real app, we would save this with a parent_id pointing to the message before it
    // to maintain the tree structure. For now, we just append it to the chat.
    await saveMessage(currentChatId, editedMsg);

    // Simulate new response
    setTimeout(async () => {
      const assistantMsg: Message = {
        role: 'assistant',
        content: `This is a new response to your edited message: "${newContent}"`,
        model: selectedModel
      }
      setMessages(prev => [...prev, assistantMsg])
      await saveMessage(currentChatId!, assistantMsg)
    }, 1000)
  }

  return (
    <div className="flex h-screen bg-background text-foreground overflow-hidden">

      {/* Sidebar */}
      <aside className={`${isSidebarOpen ? 'w-64' : 'w-0'} transition-all duration-300 bg-card border-r border-border flex flex-col overflow-hidden flex-shrink-0`}>
        <div className="p-4 flex items-center justify-between border-b border-border">
          <h1 className="text-xl font-bold text-primary whitespace-nowrap">EasyWebUI</h1>
        </div>

        <div className="p-4">
          <button
            onClick={() => { setCurrentChatId(null); setMessages([]); }}
            className="w-full flex items-center gap-2 bg-primary text-primary-foreground px-4 py-2 rounded-md hover:opacity-90 transition-opacity"
          >
            <Plus size={18} />
            {t('new_chat')}
          </button>
        </div>

        <div className="flex-1 overflow-y-auto p-4 space-y-1">
          <div className="text-xs font-semibold text-muted-foreground mb-2 uppercase tracking-wider">Recent</div>
          {chats.map(chat => (
            <button
              key={chat.id}
              onClick={() => setCurrentChatId(chat.id)}
              className={`w-full text-left px-3 py-2 rounded-md text-sm truncate transition-colors ${currentChatId === chat.id ? 'bg-accent font-medium' : 'hover:bg-accent/50'}`}
            >
              {chat.title || 'New Chat'}
            </button>
          ))}
        </div>

        <div className="p-4 border-t border-border space-y-1">
          <button
            onClick={() => setIsModelBuilderOpen(true)}
            className="w-full flex items-center gap-2 px-3 py-2 rounded-md hover:bg-accent text-sm"
          >
            <Wrench size={18} />
            {t('model_builder')}
          </button>
          <button
            onClick={() => setIsSettingsOpen(true)}
            className="w-full flex items-center gap-2 px-3 py-2 rounded-md hover:bg-accent text-sm"
          >
            <Settings size={18} />
            {t('settings')}
          </button>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex-1 flex flex-col min-w-0">
        {/* Header */}
        <header className="bg-background border-b border-border p-4 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <button
              onClick={() => setIsSidebarOpen(!isSidebarOpen)}
              className="p-2 rounded-md hover:bg-accent text-foreground"
            >
              <Menu size={20} />
            </button>

            {/* Model Selector */}
            <div className="relative">
              <button
                onClick={() => setIsModelDropdownOpen(!isModelDropdownOpen)}
                className="flex items-center gap-2 text-lg font-semibold hover:bg-accent px-3 py-1.5 rounded-md transition-colors"
              >
                {selectedModel}
                <ChevronDown size={16} className="text-muted-foreground" />
              </button>

              {isModelDropdownOpen && (
                <div className="absolute top-full left-0 mt-1 w-64 bg-card border border-border rounded-md shadow-lg z-50 py-1">
                  {availableModels.ollama?.length > 0 && (
                    <>
                      <div className="px-3 py-2 text-xs font-semibold text-muted-foreground uppercase tracking-wider">Ollama</div>
                      {availableModels.ollama.map(model => (
                        <button
                          key={model}
                          onClick={() => { setSelectedModel(model); setSelectedProvider('ollama'); setIsModelDropdownOpen(false); }}
                          className="w-full text-left px-4 py-2 hover:bg-accent text-sm"
                        >
                          {model}
                        </button>
                      ))}
                    </>
                  )}
                  {availableModels.openai?.length > 0 && (
                    <>
                      <div className="px-3 py-2 text-xs font-semibold text-muted-foreground uppercase tracking-wider border-t border-border mt-1">OpenAI</div>
                      {availableModels.openai.map(model => (
                        <button
                          key={model}
                          onClick={() => { setSelectedModel(model); setSelectedProvider('openai'); setIsModelDropdownOpen(false); }}
                          className="w-full text-left px-4 py-2 hover:bg-accent text-sm"
                        >
                          {model}
                        </button>
                      ))}
                    </>
                  )}
                  {availableModels.anthropic?.length > 0 && (
                    <>
                      <div className="px-3 py-2 text-xs font-semibold text-muted-foreground uppercase tracking-wider border-t border-border mt-1">Anthropic</div>
                      {availableModels.anthropic.map(model => (
                        <button
                          key={model}
                          onClick={() => { setSelectedModel(model); setSelectedProvider('anthropic'); setIsModelDropdownOpen(false); }}
                          className="w-full text-left px-4 py-2 hover:bg-accent text-sm"
                        >
                          {model}
                        </button>
                      ))}
                    </>
                  )}
                  {availableModels.google?.length > 0 && (
                    <>
                      <div className="px-3 py-2 text-xs font-semibold text-muted-foreground uppercase tracking-wider border-t border-border mt-1">Google</div>
                      {availableModels.google.map(model => (
                        <button
                          key={model}
                          onClick={() => { setSelectedModel(model); setSelectedProvider('google'); setIsModelDropdownOpen(false); }}
                          className="w-full text-left px-4 py-2 hover:bg-accent text-sm"
                        >
                          {model}
                        </button>
                      ))}
                    </>
                  )}
                  {availableModels.groq?.length > 0 && (
                    <>
                      <div className="px-3 py-2 text-xs font-semibold text-muted-foreground uppercase tracking-wider border-t border-border mt-1">Groq</div>
                      {availableModels.groq.map(model => (
                        <button
                          key={model}
                          onClick={() => { setSelectedModel(model); setSelectedProvider('groq'); setIsModelDropdownOpen(false); }}
                          className="w-full text-left px-4 py-2 hover:bg-accent text-sm"
                        >
                          {model}
                        </button>
                      ))}
                    </>
                  )}
                </div>
              )}
            </div>
          </div>

          <div className="flex items-center gap-2">
            <button
              onClick={() => setIsVoiceCallActive(!isVoiceCallActive)}
              className={`p-2 rounded-md transition-colors ${isVoiceCallActive ? 'bg-red-500/10 text-red-500 hover:bg-red-500/20' : 'hover:bg-accent text-muted-foreground hover:text-foreground'}`}
              title="Voice Call"
            >
              <Mic size={20} />
            </button>
            <button
              onClick={() => setIsVideoCallActive(!isVideoCallActive)}
              className={`p-2 rounded-md transition-colors ${isVideoCallActive ? 'bg-red-500/10 text-red-500 hover:bg-red-500/20' : 'hover:bg-accent text-muted-foreground hover:text-foreground'}`}
              title="Video Call"
            >
              <Video size={20} />
            </button>
            <button
              onClick={() => setIsImageGenModalOpen(true)}
              className="p-2 rounded-md hover:bg-accent text-muted-foreground hover:text-foreground transition-colors"
              title="Generate Image"
            >
              <ImageIcon size={20} />
            </button>
            <a
              href="http://localhost:5174"
              target="_blank"
              rel="noopener noreferrer"
              className="p-2 rounded-md hover:bg-accent text-muted-foreground hover:text-foreground transition-colors"
              title="Documentation"
            >
              <BookOpen size={20} />
            </a>
            <div className="w-px h-6 bg-border mx-2"></div>
            <button
              onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
              className="p-2 rounded-md hover:bg-accent text-foreground text-sm"
            >
              {theme === 'dark' ? 'Light Mode' : 'Dark Mode'}
            </button>
          </div>
        </header>

        {/* Active Call Banner */}
        {(isVoiceCallActive || isVideoCallActive) && (
          <div className="bg-red-500/10 border-b border-red-500/20 p-3 flex items-center justify-center gap-3 text-red-500 animate-in slide-in-from-top-2">
            <div className="w-2 h-2 rounded-full bg-red-500 animate-pulse"></div>
            <span className="font-medium text-sm">
              {isVideoCallActive ? 'Video' : 'Voice'} Call Active
            </span>
            <button
              onClick={() => { setIsVoiceCallActive(false); setIsVideoCallActive(false); }}
              className="ml-4 px-3 py-1 bg-red-500 text-white rounded-md text-xs font-medium hover:bg-red-600 transition-colors"
            >
              End Call
            </button>
          </div>
        )}

        {/* Chat Area */}
        <main className="flex-1 overflow-y-auto p-4 space-y-6 relative">
          {/* Video Call Overlay */}
          {isVideoCallActive && (
            <div className="absolute top-4 right-4 w-64 h-48 bg-black rounded-xl border border-border shadow-2xl overflow-hidden z-10 flex items-center justify-center">
              <Video size={32} className="text-muted-foreground opacity-50" />
              <div className="absolute bottom-2 left-2 text-xs text-white bg-black/50 px-2 py-1 rounded">You</div>
            </div>
          )}
          {messages.map((msg, index) => (
            <div key={index} className={`flex ${msg.role === 'user' ? 'justify-end' : 'justify-start'}`}>
              <div className={`flex max-w-3xl ${msg.role === 'user' ? 'flex-row-reverse' : 'flex-row'}`}>
                <div className={`flex-shrink-0 h-8 w-8 rounded-full flex items-center justify-center ${msg.role === 'user' ? 'bg-primary ml-3' : 'bg-secondary mr-3'}`}>
                  {msg.role === 'user' ? <User size={18} className="text-primary-foreground" /> : <Bot size={18} className="text-secondary-foreground" />}
                </div>
                <div className={`px-4 py-3 rounded-2xl group relative ${msg.role === 'user' ? 'bg-primary text-primary-foreground rounded-tr-none' : 'bg-card border border-border rounded-tl-none shadow-sm'}`}>
                  <div className={`prose dark:prose-invert ${msg.role === 'user' ? 'prose-invert' : ''} max-w-none`}>
                    <ReactMarkdown
                      remarkPlugins={[remarkGfm, remarkMath]}
                      rehypePlugins={[rehypeKatex]}
                      components={{
                        code({ className, children, ...props }) {
                          const match = /language-(\w+)/.exec(className || '')
                          const codeString = String(children).replace(/\n$/, '')
                          
                          // If it has a language class, it's a fenced code block
                          if (match) {
                            return (
                              <CodeBlock
                                language={match[1]}
                                value={codeString}
                              />
                            )
                          }
                          
                          // Check if it's a block code (multi-line without language)
                          const isBlock = codeString.includes('\n')
                          if (isBlock) {
                            return (
                              <CodeBlock
                                language=""
                                value={codeString}
                              />
                            )
                          }
                          
                          // Inline code
                          return <InlineCode {...props}>{children}</InlineCode>
                        },
                        // Style tables nicely
                        table({ children }) {
                          return (
                            <div className="overflow-x-auto my-3 rounded-lg border border-white/[0.06]">
                              <table className="min-w-full">{children}</table>
                            </div>
                          )
                        },
                      }}
                    >
                      {msg.content}
                    </ReactMarkdown>
                  </div>
                  {msg.role === 'user' && (
                    <button
                      onClick={() => {
                        const newContent = prompt("Edit message:", msg.content);
                        if (newContent && newContent !== msg.content) {
                          handleEditMessage(index, newContent);
                        }
                      }}
                      className="absolute -left-8 top-2 p-1 text-muted-foreground hover:text-foreground opacity-0 group-hover:opacity-100 transition-opacity"
                      title="Edit Message"
                    >
                      <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M17 3a2.828 2.828 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5L17 3z"></path></svg>
                    </button>
                  )}
                </div>
              </div>
            </div>
          ))}
        </main>

        {/* Input Area */}
        <footer className="bg-background p-4 border-t border-border">
          <div className="max-w-4xl mx-auto relative">
            {isAgentWorking && (
              <div className="absolute -top-10 left-0 right-0 flex justify-center z-10">
                <div className="bg-primary/20 text-primary text-xs font-medium px-4 py-1.5 rounded-full flex items-center gap-2 animate-pulse shadow-sm border border-primary/30 backdrop-blur-sm">
                  <TerminalSquare size={14} />
                  Agent is working on your task...
                </div>
              </div>
            )}
            <div className="relative flex flex-col gap-2 bg-card border border-border rounded-xl p-2 shadow-sm focus-within:ring-2 focus-within:ring-primary focus-within:border-primary transition-all">
              <div className="flex items-center justify-between px-2 pb-2 border-b border-border/50">
                <div className="flex items-center gap-2">
                  <button
                    onClick={() => setIsAgenticMode(!isAgenticMode)}
                    className={`flex items-center gap-2 px-3 py-1.5 rounded-md text-xs font-medium transition-all ${isAgenticMode ? 'bg-primary text-primary-foreground shadow-sm' : 'bg-muted text-muted-foreground hover:bg-accent hover:text-foreground'}`}
                    title={isAgenticMode ? "Agentic Mode: ON (Will execute code and tools)" : "Agentic Mode: OFF"}
                  >
                    <TerminalSquare size={14} />
                    {isAgenticMode ? t('agentic_mode_on') : t('agentic_mode_off')}
                  </button>
                </div>
              </div>
              <div className="relative flex-1 flex items-end">
                <textarea
                  value={input}
                  onChange={(e) => setInput(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !e.shiftKey) {
                      e.preventDefault()
                      handleSend()
                    }
                  }}
                  placeholder={isAgenticMode ? t('describe_task') : t('type_message')}
                  className="w-full bg-transparent border-none pl-2 pr-12 py-2 outline-none resize-none text-foreground min-h-[44px] max-h-32"
                  rows={1}
                  disabled={isAgentWorking}
                />
                <button
                  onClick={handleSend}
                  disabled={isAgentWorking || !input.trim()}
                  className="absolute right-1 bottom-1 p-2 text-primary hover:bg-primary/10 rounded-lg transition-colors disabled:opacity-50 disabled:hover:bg-transparent"
                >
                  <Send size={20} />
                </button>
              </div>
            </div>
          </div>
        </footer>
      </div>

      {/* Model Builder Modal */}
      {isModelBuilderOpen && (
        <div className="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="bg-card w-full max-w-3xl rounded-xl shadow-2xl flex flex-col max-h-[90vh] border border-border overflow-hidden animate-in zoom-in-95 duration-200">
            <div className="flex items-center justify-between px-6 py-4 border-b border-border bg-muted/30">
              <h2 className="text-xl font-semibold flex items-center gap-2">
                <Wrench size={20} className="text-primary" />
                Model Builder
              </h2>
              <button onClick={() => setIsModelBuilderOpen(false)} className="p-2 hover:bg-accent rounded-full transition-colors text-muted-foreground hover:text-foreground">
                <X size={20} />
              </button>
            </div>
            <div className="flex-1 overflow-y-auto p-6 space-y-6">
              <div className="grid grid-cols-2 gap-6">
                <div className="space-y-4">
                  <div className="space-y-2">
                    <label className="block text-sm font-medium text-foreground">Model Name</label>
                    <input type="text" placeholder="e.g., my-custom-assistant" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all" />
                  </div>
                  <div className="space-y-2">
                    <label className="block text-sm font-medium text-foreground">Base Model</label>
                    <select className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all">
                      <option>llama3:latest</option>
                      <option>mistral:latest</option>
                    </select>
                  </div>
                </div>
                <div className="space-y-2">
                  <label className="block text-sm font-medium text-foreground">Avatar</label>
                  <div className="border-2 border-dashed border-border rounded-lg h-24 flex items-center justify-center text-muted-foreground hover:bg-accent/50 transition-colors cursor-pointer">
                    Click to upload avatar
                  </div>
                </div>
              </div>

              <div className="space-y-2">
                <label className="block text-sm font-medium text-foreground">System Prompt (Character Definition)</label>
                <textarea
                  className="w-full bg-background border border-border rounded-lg px-4 py-3 focus:ring-2 focus:ring-primary outline-none transition-all resize-y font-mono text-sm"
                  rows={6}
                  placeholder="Define the personality, rules, and behavior of this model..."
                />
              </div>

              <div className="space-y-2">
                <label className="block text-sm font-medium text-foreground">Knowledge Base (RAG)</label>
                <div className="border border-border rounded-lg p-4 bg-background">
                  <p className="text-sm text-muted-foreground mb-3">Attach specific documents to this model's knowledge base.</p>
                  <button className="px-4 py-2 bg-secondary text-secondary-foreground rounded-md text-sm font-medium hover:bg-secondary/80 transition-colors">
                    + Add Documents
                  </button>
                </div>
              </div>
            </div>
            <div className="p-4 border-t border-border bg-muted/10 flex justify-end gap-3">
              <button onClick={() => setIsModelBuilderOpen(false)} className="px-4 py-2 text-muted-foreground hover:text-foreground font-medium transition-colors">Cancel</button>
              <button className="px-6 py-2 bg-primary text-primary-foreground rounded-lg font-medium hover:opacity-90 transition-opacity">Save & Create Model</button>
            </div>
          </div>
        </div>
      )}

      {/* Image Generation Modal */}
      {isImageGenModalOpen && (
        <div className="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="bg-card w-full max-w-2xl rounded-xl shadow-2xl flex flex-col border border-border overflow-hidden animate-in zoom-in-95 duration-200">
            <div className="flex items-center justify-between px-6 py-4 border-b border-border bg-muted/30">
              <h2 className="text-xl font-semibold flex items-center gap-2">
                <ImageIcon size={20} className="text-primary" />
                Generate Image
              </h2>
              <button onClick={() => setIsImageGenModalOpen(false)} className="p-2 hover:bg-accent rounded-full transition-colors text-muted-foreground hover:text-foreground">
                <X size={20} />
              </button>
            </div>
            <div className="p-6 space-y-6">
              <div className="space-y-2">
                <label className="block text-sm font-medium text-foreground">Prompt</label>
                <textarea
                  className="w-full bg-background border border-border rounded-lg px-4 py-3 focus:ring-2 focus:ring-primary outline-none transition-all resize-none"
                  rows={3}
                  placeholder="Describe the image you want to generate..."
                />
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <label className="block text-sm font-medium text-foreground">Engine</label>
                  <select className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all">
                    <option>DALL-E 3</option>
                    <option>ComfyUI (Local)</option>
                    <option>AUTOMATIC1111 (Local)</option>
                  </select>
                </div>
                <div className="space-y-2">
                  <label className="block text-sm font-medium text-foreground">Size</label>
                  <select className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all">
                    <option>1024x1024</option>
                    <option>1024x1792 (Portrait)</option>
                    <option>1792x1024 (Landscape)</option>
                  </select>
                </div>
              </div>
              <div className="flex justify-end pt-4 border-t border-border">
                <button className="px-6 py-2 bg-primary text-primary-foreground rounded-lg font-medium hover:opacity-90 transition-opacity flex items-center gap-2">
                  <ImageIcon size={18} />
                  Generate
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Settings Modal */}
      {isSettingsOpen && (
        <div className="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center z-50 p-4 sm:p-6">
          <div className="bg-card w-full max-w-4xl rounded-xl shadow-2xl flex flex-col max-h-[85vh] border border-border overflow-hidden">
            <div className="flex items-center justify-between px-6 py-4 border-b border-border bg-muted/30">
              <h2 className="text-xl font-semibold tracking-tight">Settings</h2>
              <button onClick={() => setIsSettingsOpen(false)} className="p-2 hover:bg-accent rounded-full transition-colors text-muted-foreground hover:text-foreground">
                <X size={20} />
              </button>
            </div>
            <div className="flex flex-1 overflow-hidden min-h-[500px]">
              {/* Settings Sidebar */}
              <div className="w-56 border-r border-border p-4 flex flex-col gap-1 bg-muted/10">
                <button onClick={() => setSettingsTab('general')} className={`text-left px-4 py-2.5 rounded-lg text-sm transition-colors ${settingsTab === 'general' ? 'bg-primary/10 text-primary font-medium' : 'hover:bg-accent text-muted-foreground hover:text-foreground'}`}>{t('general')}</button>
                <button onClick={() => setSettingsTab('models')} className={`text-left px-4 py-2.5 rounded-lg text-sm transition-colors ${settingsTab === 'models' ? 'bg-primary/10 text-primary font-medium' : 'hover:bg-accent text-muted-foreground hover:text-foreground'}`}>{t('model_providers')}</button>
                <button onClick={() => setSettingsTab('rag')} className={`text-left px-4 py-2.5 rounded-lg text-sm transition-colors ${settingsTab === 'rag' ? 'bg-primary/10 text-primary font-medium' : 'hover:bg-accent text-muted-foreground hover:text-foreground'}`}>{t('documents_rag')}</button>
                <button onClick={() => setSettingsTab('plugins')} className={`text-left px-4 py-2.5 rounded-lg text-sm transition-colors ${settingsTab === 'plugins' ? 'bg-primary/10 text-primary font-medium' : 'hover:bg-accent text-muted-foreground hover:text-foreground'}`}>{t('plugins_tools')}</button>
                <button onClick={() => setSettingsTab('agentic')} className={`text-left px-4 py-2.5 rounded-lg text-sm transition-colors ${settingsTab === 'agentic' ? 'bg-primary/10 text-primary font-medium' : 'hover:bg-accent text-muted-foreground hover:text-foreground'}`}>Agentic Workflows</button>
                <button onClick={() => setSettingsTab('users')} className={`text-left px-4 py-2.5 rounded-lg text-sm transition-colors ${settingsTab === 'users' ? 'bg-primary/10 text-primary font-medium' : 'hover:bg-accent text-muted-foreground hover:text-foreground'}`}>{t('user_management')}</button>
                <button onClick={() => setSettingsTab('advanced')} className={`text-left px-4 py-2.5 rounded-lg text-sm transition-colors ${settingsTab === 'advanced' ? 'bg-primary/10 text-primary font-medium' : 'hover:bg-accent text-muted-foreground hover:text-foreground'}`}>{t('advanced')}</button>
              </div>
              {/* Settings Content */}
              <div className="flex-1 p-8 overflow-y-auto bg-background">
                <div className="max-w-2xl mx-auto">
                  {settingsTab === 'general' && (
                    <div className="animate-in fade-in slide-in-from-bottom-4 duration-300">
                      <h3 className="text-2xl font-semibold mb-6">{t('general')} {t('settings')}</h3>
                      <div className="space-y-6">
                        <div className="grid grid-cols-2 gap-4">
                          <div className="space-y-2">
                            <label className="block text-sm font-medium text-foreground">{t('theme')}</label>
                            <select
                              value={theme}
                              onChange={(e) => setTheme(e.target.value as 'light' | 'dark' | 'system')}
                              className="w-full bg-card border border-border rounded-lg px-4 py-2.5 focus:ring-2 focus:ring-primary focus:border-primary outline-none transition-all"
                            >
                              <option value="system">{t('system_default')}</option>
                              <option value="light">{t('light_mode')}</option>
                              <option value="dark">{t('dark_mode')}</option>
                            </select>
                          </div>
                          <div className="space-y-2">
                            <label className="block text-sm font-medium text-foreground flex items-center gap-2"><Globe size={16} /> Language</label>
                            <select
                              value={i18n.language}
                              onChange={(e) => {
                                i18n.changeLanguage(e.target.value);
                                localStorage.setItem('language', e.target.value);
                              }}
                              className="w-full bg-card border border-border rounded-lg px-4 py-2.5 focus:ring-2 focus:ring-primary focus:border-primary outline-none transition-all"
                            >
                              <option value="en">English</option>
                              <option value="es">Español</option>
                              <option value="fr">Français</option>
                            </select>
                          </div>
                        </div>
                        <div className="space-y-2">
                          <label className="block text-sm font-medium text-foreground">System Prompt</label>
                          <p className="text-xs text-muted-foreground mb-2">This prompt will be prepended to all conversations.</p>
                          <textarea
                            className="w-full bg-card border border-border rounded-lg px-4 py-3 focus:ring-2 focus:ring-primary focus:border-primary outline-none transition-all resize-y font-mono text-sm"
                            rows={5}
                            placeholder="You are a helpful, respectful, and honest assistant."
                          />
                        </div>
                        <div className="space-y-2">
                          <label className="block text-sm font-medium text-foreground">Default Model</label>
                          <select className="w-full bg-card border border-border rounded-lg px-4 py-2.5 focus:ring-2 focus:ring-primary focus:border-primary outline-none transition-all">
                            <option>llama3:latest</option>
                            <option>gpt-4-turbo</option>
                          </select>
                        </div>
                        <div className="flex items-center justify-between p-4 border border-border rounded-lg bg-card">
                          <div>
                            <h5 className="font-medium">Save Chat History</h5>
                            <p className="text-xs text-muted-foreground">Automatically save conversations to the database.</p>
                          </div>
                          <label className="relative inline-flex items-center cursor-pointer">
                            <input type="checkbox" className="sr-only peer" defaultChecked />
                            <div className="w-11 h-6 bg-muted peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary"></div>
                          </label>
                        </div>
                      </div>
                    </div>
                  )}
                  {settingsTab === 'rag' && (
                    <div className="animate-in fade-in slide-in-from-bottom-4 duration-300">
                      <h3 className="text-2xl font-semibold mb-2">Documents & RAG</h3>
                      <p className="text-sm text-muted-foreground mb-6">Configure Retrieval-Augmented Generation settings.</p>

                      <div className="space-y-6">
                        <div className="space-y-4">
                          <h4 className="text-lg font-medium">Embedding Model</h4>
                          <div className="p-4 border border-border rounded-lg bg-card space-y-4">
                            <div>
                              <label className="block text-sm font-medium text-muted-foreground mb-1">Provider</label>
                              <select className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all">
                                <option>Ollama (Local)</option>
                                <option>OpenAI</option>
                              </select>
                            </div>
                            <div>
                              <label className="block text-sm font-medium text-muted-foreground mb-1">Model Name</label>
                              <input type="text" defaultValue="nomic-embed-text" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                            </div>
                          </div>
                        </div>

                        <div className="space-y-4">
                          <h4 className="text-lg font-medium">Chunking Strategy</h4>
                          <div className="grid grid-cols-2 gap-4">
                            <div className="p-4 border border-border rounded-lg bg-card">
                              <label className="block text-sm font-medium text-muted-foreground mb-1">Chunk Size (Tokens)</label>
                              <input type="number" defaultValue="500" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all" />
                            </div>
                            <div className="p-4 border border-border rounded-lg bg-card">
                              <label className="block text-sm font-medium text-muted-foreground mb-1">Chunk Overlap</label>
                              <input type="number" defaultValue="50" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all" />
                            </div>
                          </div>
                        </div>

                        <div className="space-y-4">
                          <h4 className="text-lg font-medium">Retrieval Parameters</h4>
                          <div className="p-4 border border-border rounded-lg bg-card">
                            <label className="block text-sm font-medium text-muted-foreground mb-1">Top K (Results to inject)</label>
                            <input type="number" defaultValue="4" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all" />
                          </div>
                        </div>
                      </div>
                    </div>
                  )}
                  {settingsTab === 'models' && (
                    <div className="animate-in fade-in slide-in-from-bottom-4 duration-300">
                      <h3 className="text-2xl font-semibold mb-2">Model Providers</h3>
                      <p className="text-sm text-muted-foreground mb-6">Configure connections to local and cloud LLM providers.</p>

                      <div className="space-y-6">
                        {/* Ollama */}
                        <div className="border border-border rounded-xl bg-card shadow-sm overflow-hidden">
                          <button onClick={() => toggleProvider('ollama')} className="w-full flex items-center justify-between p-5 bg-muted/30 hover:bg-muted/50 transition-colors">
                            <div className="flex items-center gap-3">
                              <div className="w-8 h-8 rounded-full bg-primary/10 flex items-center justify-center text-primary font-bold">O</div>
                              <h4 className="text-lg font-medium flex items-center gap-2">
                                Ollama
                                {providerSettings.ollama_url ? <CheckCircle2 size={16} className="text-green-500" /> : <XCircle size={16} className="text-red-500" />}
                              </h4>
                            </div>
                            <ChevronDown size={20} className={`text-muted-foreground transition-transform ${expandedProviders.ollama ? 'rotate-180' : ''}`} />
                          </button>
                          {expandedProviders.ollama && (
                            <div className="p-5 border-t border-border space-y-4">
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">Base URL</label>
                                <input type="text" value={providerSettings.ollama_url || ''} onChange={(e) => updateProviderSetting('ollama_url', e.target.value)} className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                              </div>
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">Model Name</label>
                                <select
                                  value={availableModels.ollama?.includes(providerSettings.ollama_model) ? providerSettings.ollama_model : (providerSettings.ollama_model === 'custom' ? 'custom' : '')}
                                  onChange={(e) => updateProviderSetting('ollama_model', e.target.value)}
                                  className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm"
                                >
                                  <option value="" disabled>Select a model</option>
                                  {availableModels.ollama?.map(m => <option key={m} value={m}>{m}</option>)}
                                  <option value="custom">Custom...</option>
                                </select>
                                {(!availableModels.ollama?.includes(providerSettings.ollama_model) && providerSettings.ollama_model !== '') || providerSettings.ollama_model === 'custom' ? (
                                  <input type="text" value={providerSettings.ollama_model === 'custom' ? '' : providerSettings.ollama_model || ''} onChange={(e) => updateProviderSetting('ollama_model', e.target.value)} placeholder="Enter custom model name" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm mt-2" />
                                ) : null}
                              </div>
                            </div>
                          )}
                        </div>

                        {/* OpenAI */}
                        <div className="border border-border rounded-xl bg-card shadow-sm overflow-hidden">
                          <button onClick={() => toggleProvider('openai')} className="w-full flex items-center justify-between p-5 bg-muted/30 hover:bg-muted/50 transition-colors">
                            <div className="flex items-center gap-3">
                              <div className="w-8 h-8 rounded-full bg-green-500/10 flex items-center justify-center text-green-500 font-bold">O</div>
                              <h4 className="text-lg font-medium flex items-center gap-2">
                                OpenAI <span className="text-sm font-normal text-muted-foreground ml-2">(or compatible)</span>
                                {providerSettings.openai_api_key ? <CheckCircle2 size={16} className="text-green-500" /> : <XCircle size={16} className="text-red-500" />}
                              </h4>
                            </div>
                            <ChevronDown size={20} className={`text-muted-foreground transition-transform ${expandedProviders.openai ? 'rotate-180' : ''}`} />
                          </button>
                          {expandedProviders.openai && (
                            <div className="p-5 border-t border-border space-y-4">
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">Base URL</label>
                                <input type="text" value={providerSettings.openai_url || ''} onChange={(e) => updateProviderSetting('openai_url', e.target.value)} className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                              </div>
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">API Key</label>
                                <input type="password" value={providerSettings.openai_api_key || ''} onChange={(e) => updateProviderSetting('openai_api_key', e.target.value)} placeholder="sk-..." className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                              </div>
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">Model Name</label>
                                <select
                                  value={availableModels.openai?.includes(providerSettings.openai_model) ? providerSettings.openai_model : (providerSettings.openai_model === 'custom' ? 'custom' : '')}
                                  onChange={(e) => updateProviderSetting('openai_model', e.target.value)}
                                  className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm"
                                >
                                  <option value="" disabled>Select a model</option>
                                  {availableModels.openai?.map(m => <option key={m} value={m}>{m}</option>)}
                                  <option value="custom">Custom...</option>
                                </select>
                                {(!availableModels.openai?.includes(providerSettings.openai_model) && providerSettings.openai_model !== '') || providerSettings.openai_model === 'custom' ? (
                                  <input type="text" value={providerSettings.openai_model === 'custom' ? '' : providerSettings.openai_model || ''} onChange={(e) => updateProviderSetting('openai_model', e.target.value)} placeholder="Enter custom model name" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm mt-2" />
                                ) : null}
                              </div>
                            </div>
                          )}
                        </div>

                        {/* Anthropic */}
                        <div className="border border-border rounded-xl bg-card shadow-sm overflow-hidden">
                          <button onClick={() => toggleProvider('anthropic')} className="w-full flex items-center justify-between p-5 bg-muted/30 hover:bg-muted/50 transition-colors">
                            <div className="flex items-center gap-3">
                              <div className="w-8 h-8 rounded-full bg-orange-500/10 flex items-center justify-center text-orange-500 font-bold">A</div>
                              <h4 className="text-lg font-medium flex items-center gap-2">
                                Anthropic
                                {providerSettings.anthropic_api_key ? <CheckCircle2 size={16} className="text-green-500" /> : <XCircle size={16} className="text-red-500" />}
                              </h4>
                            </div>
                            <ChevronDown size={20} className={`text-muted-foreground transition-transform ${expandedProviders.anthropic ? 'rotate-180' : ''}`} />
                          </button>
                          {expandedProviders.anthropic && (
                            <div className="p-5 border-t border-border space-y-4">
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">Base URL</label>
                                <input type="text" value={providerSettings.anthropic_url || ''} onChange={(e) => updateProviderSetting('anthropic_url', e.target.value)} className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                              </div>
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">API Key</label>
                                <input type="password" value={providerSettings.anthropic_api_key || ''} onChange={(e) => updateProviderSetting('anthropic_api_key', e.target.value)} placeholder="sk-ant-..." className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                              </div>
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">Model Name</label>
                                <select
                                  value={availableModels.anthropic?.includes(providerSettings.anthropic_model) ? providerSettings.anthropic_model : (providerSettings.anthropic_model === 'custom' ? 'custom' : '')}
                                  onChange={(e) => updateProviderSetting('anthropic_model', e.target.value)}
                                  className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm"
                                >
                                  <option value="" disabled>Select a model</option>
                                  {availableModels.anthropic?.map(m => <option key={m} value={m}>{m}</option>)}
                                  <option value="custom">Custom...</option>
                                </select>
                                {(!availableModels.anthropic?.includes(providerSettings.anthropic_model) && providerSettings.anthropic_model !== '') || providerSettings.anthropic_model === 'custom' ? (
                                  <input type="text" value={providerSettings.anthropic_model === 'custom' ? '' : providerSettings.anthropic_model || ''} onChange={(e) => updateProviderSetting('anthropic_model', e.target.value)} placeholder="Enter custom model name" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm mt-2" />
                                ) : null}
                              </div>
                            </div>
                          )}
                        </div>

                        {/* Google */}
                        <div className="border border-border rounded-xl bg-card shadow-sm overflow-hidden">
                          <button onClick={() => toggleProvider('google')} className="w-full flex items-center justify-between p-5 bg-muted/30 hover:bg-muted/50 transition-colors">
                            <div className="flex items-center gap-3">
                              <div className="w-8 h-8 rounded-full bg-blue-500/10 flex items-center justify-center text-blue-500 font-bold">G</div>
                              <h4 className="text-lg font-medium flex items-center gap-2">
                                Google Gemini
                                {providerSettings.google_api_key ? <CheckCircle2 size={16} className="text-green-500" /> : <XCircle size={16} className="text-red-500" />}
                              </h4>
                            </div>
                            <ChevronDown size={20} className={`text-muted-foreground transition-transform ${expandedProviders.google ? 'rotate-180' : ''}`} />
                          </button>
                          {expandedProviders.google && (
                            <div className="p-5 border-t border-border space-y-4">
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">API Key</label>
                                <input type="password" value={providerSettings.google_api_key || ''} onChange={(e) => updateProviderSetting('google_api_key', e.target.value)} placeholder="AIza..." className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                              </div>
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">Model Name</label>
                                <select
                                  value={availableModels.google?.includes(providerSettings.google_model) ? providerSettings.google_model : (providerSettings.google_model === 'custom' ? 'custom' : '')}
                                  onChange={(e) => updateProviderSetting('google_model', e.target.value)}
                                  className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm"
                                >
                                  <option value="" disabled>Select a model</option>
                                  {availableModels.google?.map(m => <option key={m} value={m}>{m}</option>)}
                                  <option value="custom">Custom...</option>
                                </select>
                                {(!availableModels.google?.includes(providerSettings.google_model) && providerSettings.google_model !== '') || providerSettings.google_model === 'custom' ? (
                                  <input type="text" value={providerSettings.google_model === 'custom' ? '' : providerSettings.google_model || ''} onChange={(e) => updateProviderSetting('google_model', e.target.value)} placeholder="Enter custom model name" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm mt-2" />
                                ) : null}
                              </div>
                            </div>
                          )}
                        </div>

                        {/* Groq */}
                        <div className="border border-border rounded-xl bg-card shadow-sm overflow-hidden">
                          <button onClick={() => toggleProvider('groq')} className="w-full flex items-center justify-between p-5 bg-muted/30 hover:bg-muted/50 transition-colors">
                            <div className="flex items-center gap-3">
                              <div className="w-8 h-8 rounded-full bg-purple-500/10 flex items-center justify-center text-purple-500 font-bold">G</div>
                              <h4 className="text-lg font-medium flex items-center gap-2">
                                Groq
                                {providerSettings.groq_api_key ? <CheckCircle2 size={16} className="text-green-500" /> : <XCircle size={16} className="text-red-500" />}
                              </h4>
                            </div>
                            <ChevronDown size={20} className={`text-muted-foreground transition-transform ${expandedProviders.groq ? 'rotate-180' : ''}`} />
                          </button>
                          {expandedProviders.groq && (
                            <div className="p-5 border-t border-border space-y-4">
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">Base URL</label>
                                <input type="text" value={providerSettings.groq_url || ''} onChange={(e) => updateProviderSetting('groq_url', e.target.value)} className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                              </div>
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">API Key</label>
                                <input type="password" value={providerSettings.groq_api_key || ''} onChange={(e) => updateProviderSetting('groq_api_key', e.target.value)} placeholder="gsk_..." className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                              </div>
                              <div className="space-y-2">
                                <label className="block text-sm font-medium text-muted-foreground">Model Name</label>
                                <select
                                  value={availableModels.groq?.includes(providerSettings.groq_model) ? providerSettings.groq_model : (providerSettings.groq_model === 'custom' ? 'custom' : '')}
                                  onChange={(e) => updateProviderSetting('groq_model', e.target.value)}
                                  className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm"
                                >
                                  <option value="" disabled>Select a model</option>
                                  {availableModels.groq?.map(m => <option key={m} value={m}>{m}</option>)}
                                  <option value="custom">Custom...</option>
                                </select>
                                {(!availableModels.groq?.includes(providerSettings.groq_model) && providerSettings.groq_model !== '') || providerSettings.groq_model === 'custom' ? (
                                  <input type="text" value={providerSettings.groq_model === 'custom' ? '' : providerSettings.groq_model || ''} onChange={(e) => updateProviderSetting('groq_model', e.target.value)} placeholder="Enter custom model name" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm mt-2" />
                                ) : null}
                              </div>
                            </div>
                          )}
                        </div>
                      </div>
                    </div>
                  )}
                  {settingsTab === 'plugins' && (
                    <div className="animate-in fade-in slide-in-from-bottom-4 duration-300">
                      <h3 className="text-2xl font-semibold mb-2">Plugins & Tools</h3>
                      <p className="text-sm text-muted-foreground mb-6">Extend functionality with WebAssembly and Python plugins.</p>

                      <div className="space-y-6">
                        {/* Python RPC Configuration */}
                        <div className="p-5 border border-border rounded-xl bg-card shadow-sm">
                          <div className="flex items-center justify-between mb-4">
                            <div className="flex items-center gap-3">
                              <div className="w-8 h-8 rounded-full bg-yellow-500/10 flex items-center justify-center text-yellow-600 font-bold">Py</div>
                              <h4 className="text-lg font-medium">Python Runner (Pipelines)</h4>
                            </div>
                            <div className="flex items-center gap-2">
                              <span className="text-xs text-muted-foreground">Status:</span>
                              <span className="w-2 h-2 rounded-full bg-red-500"></span>
                            </div>
                          </div>
                          <p className="text-sm text-muted-foreground mb-4">Connect to an external Python runner to execute native Python functions and pipelines.</p>
                          <div className="space-y-3">
                            <label className="block text-sm font-medium text-muted-foreground">Runner URL</label>
                            <div className="flex gap-2">
                              <input type="text" defaultValue="http://localhost:9099" className="flex-1 bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                              <button className="px-4 py-2 bg-secondary text-secondary-foreground rounded-lg text-sm font-medium hover:bg-secondary/80 transition-colors">Test Connection</button>
                            </div>
                          </div>
                        </div>

                        {/* Installed Plugins List */}
                        <div>
                          <div className="flex items-center justify-between mb-4">
                            <h4 className="text-lg font-medium">Installed Plugins</h4>
                            <button className="text-sm text-primary hover:underline">Browse Marketplace</button>
                          </div>
                          <div className="space-y-3">
                            {/* Built-in Web Search */}
                            <div className="flex items-center justify-between p-4 border border-border rounded-lg bg-background">
                              <div>
                                <h5 className="font-medium">Web Search (Built-in)</h5>
                                <p className="text-xs text-muted-foreground">Allows the LLM to search the web using DuckDuckGo or SearXNG.</p>
                              </div>
                              <label className="relative inline-flex items-center cursor-pointer">
                                <input type="checkbox" className="sr-only peer" defaultChecked />
                                <div className="w-11 h-6 bg-muted peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary"></div>
                              </label>
                            </div>

                            {/* Example Wasm Plugin */}
                            <div className="flex items-center justify-between p-4 border border-border rounded-lg bg-background opacity-60">
                              <div>
                                <div className="flex items-center gap-2">
                                  <h5 className="font-medium">Code Interpreter</h5>
                                  <span className="text-[10px] bg-muted px-1.5 py-0.5 rounded text-muted-foreground">Wasm</span>
                                </div>
                                <p className="text-xs text-muted-foreground">Safely execute generated code in a sandboxed environment.</p>
                              </div>
                              <button className="text-sm text-primary hover:underline">Install</button>
                            </div>
                          </div>
                        </div>
                      </div>
                    </div>
                  )}
                  {settingsTab === 'advanced' && (
                    <div className="animate-in fade-in slide-in-from-bottom-4 duration-300">
                      <h3 className="text-2xl font-semibold mb-2">Advanced Settings</h3>
                      <p className="text-sm text-muted-foreground mb-6">Configure generation parameters and system behavior.</p>

                      <div className="space-y-6">
                        <div className="p-5 border border-border rounded-xl bg-card shadow-sm space-y-4">
                          <h4 className="text-lg font-medium border-b border-border pb-2">Generation Parameters</h4>

                          <div className="grid grid-cols-2 gap-6">
                            <div>
                              <div className="flex justify-between mb-1">
                                <label className="text-sm font-medium text-muted-foreground">Temperature</label>
                                <span className="text-sm text-muted-foreground">{temperature}</span>
                              </div>
                              <input
                                type="range"
                                min="0"
                                max="2"
                                step="0.1"
                                value={temperature}
                                onChange={(e) => setTemperature(parseFloat(e.target.value))}
                                className="w-full accent-primary"
                              />
                              <p className="text-xs text-muted-foreground mt-1">Higher values make output more random.</p>
                            </div>

                            <div>
                              <div className="flex justify-between mb-1">
                                <label className="text-sm font-medium text-muted-foreground">Top P</label>
                                <span className="text-sm text-muted-foreground">{topP}</span>
                              </div>
                              <input
                                type="range"
                                min="0"
                                max="1"
                                step="0.05"
                                value={topP}
                                onChange={(e) => setTopP(parseFloat(e.target.value))}
                                className="w-full accent-primary"
                              />
                              <p className="text-xs text-muted-foreground mt-1">Limits vocabulary to top percentage of probability mass.</p>
                            </div>

                            <div>
                              <label className="block text-sm font-medium text-muted-foreground mb-1">Max Tokens</label>
                              <input type="number" placeholder="Auto" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all" />
                            </div>

                            <div>
                              <label className="block text-sm font-medium text-muted-foreground mb-1">Context Window</label>
                              <input type="number" placeholder="Auto" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all" />
                            </div>
                          </div>
                        </div>

                        <div className="p-5 border border-border rounded-xl bg-card shadow-sm space-y-4">
                          <h4 className="text-lg font-medium border-b border-border pb-2">System</h4>
                          <div className="flex items-center justify-between">
                            <div>
                              <h5 className="font-medium">Enable Markdown Rendering</h5>
                              <p className="text-xs text-muted-foreground">Render markdown and LaTeX in chat messages.</p>
                            </div>
                            <label className="relative inline-flex items-center cursor-pointer">
                              <input type="checkbox" className="sr-only peer" defaultChecked />
                              <div className="w-11 h-6 bg-muted peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary"></div>
                            </label>
                          </div>
                          <div className="flex items-center justify-between pt-4 border-t border-border">
                            <div>
                              <h5 className="font-medium text-destructive">Clear Local Storage</h5>
                              <p className="text-xs text-muted-foreground">Reset UI state and theme preferences.</p>
                            </div>
                            <button className="px-4 py-2 bg-destructive/10 text-destructive hover:bg-destructive hover:text-destructive-foreground rounded-lg text-sm font-medium transition-colors">Reset</button>
                          </div>
                        </div>
                      </div>
                    </div>
                  )}
                  {settingsTab === 'agentic' && (
                    <div className="animate-in fade-in slide-in-from-bottom-4 duration-300">
                      <h3 className="text-2xl font-semibold mb-2">Agentic Workflows</h3>
                      <p className="text-sm text-muted-foreground mb-6">Configure multi-agent collaboration and workspace settings.</p>

                      <div className="space-y-6">
                        <div className="p-5 border border-border rounded-xl bg-card shadow-sm space-y-4">
                          <h4 className="text-lg font-medium border-b border-border pb-2">Workspace</h4>
                          <div className="space-y-2">
                            <label className="block text-sm font-medium text-muted-foreground mb-1">Workspace Directory</label>
                            <input type="text" defaultValue="./data/workspace" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all font-mono text-sm" />
                            <p className="text-xs text-muted-foreground mt-1">The directory where agents can read and write files.</p>
                          </div>
                        </div>

                        <div className="p-5 border border-border rounded-xl bg-card shadow-sm space-y-4">
                          <h4 className="text-lg font-medium border-b border-border pb-2">Agent Roles</h4>

                          <div className="space-y-4">
                            <div>
                              <label className="block text-sm font-medium text-foreground mb-1">Planner Prompt</label>
                              <textarea
                                className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all resize-y font-mono text-xs"
                                rows={3}
                                defaultValue="You are an expert software architect. Break down the user's task into a clear, logical, step-by-step plan. Do not write code, only the plan."
                              />
                            </div>
                            <div>
                              <label className="block text-sm font-medium text-foreground mb-1">Coder Prompt</label>
                              <textarea
                                className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all resize-y font-mono text-xs"
                                rows={3}
                                defaultValue="You are an expert software engineer. Implement the provided plan. You have access to tools to read/write files and execute commands. Use them to write and test your code."
                              />
                            </div>
                            <div>
                              <label className="block text-sm font-medium text-foreground mb-1">Reviewer Prompt</label>
                              <textarea
                                className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all resize-y font-mono text-xs"
                                rows={3}
                                defaultValue="You are a strict code reviewer. Review the provided code against the original task. If it meets all requirements and looks correct, reply ONLY with 'APPROVED'. Otherwise, provide specific feedback on what needs to be fixed."
                              />
                            </div>
                          </div>
                        </div>

                        <div className="p-5 border border-border rounded-xl bg-card shadow-sm space-y-4">
                          <h4 className="text-lg font-medium border-b border-border pb-2">Execution Limits</h4>
                          <div className="space-y-2">
                            <label className="block text-sm font-medium text-muted-foreground mb-1">Max Iteration Loops</label>
                            <input type="number" defaultValue="3" min="1" max="10" className="w-full bg-background border border-border rounded-lg px-4 py-2 focus:ring-2 focus:ring-primary outline-none transition-all" />
                            <p className="text-xs text-muted-foreground mt-1">Maximum number of times the Coder and Reviewer can loop before failing.</p>
                          </div>
                        </div>
                      </div>
                    </div>
                  )}
                  {settingsTab === 'users' && (
                    <div className="animate-in fade-in slide-in-from-bottom-4 duration-300">
                      <div className="flex items-center justify-between mb-6">
                        <div>
                          <h3 className="text-2xl font-semibold mb-1">User Management</h3>
                          <p className="text-sm text-muted-foreground">Manage access and roles for your instance.</p>
                        </div>
                        <button className="px-4 py-2 bg-primary text-primary-foreground rounded-lg text-sm font-medium hover:opacity-90 transition-opacity">Add User</button>
                      </div>
                      <div className="border border-border rounded-xl overflow-hidden bg-card shadow-sm">
                        <table className="w-full text-sm text-left">
                          <thead className="bg-muted/50 text-muted-foreground border-b border-border">
                            <tr>
                              <th className="px-6 py-3 font-medium">Username</th>
                              <th className="px-6 py-3 font-medium">Role</th>
                              <th className="px-6 py-3 font-medium text-right">Actions</th>
                            </tr>
                          </thead>
                          <tbody className="divide-y divide-border">
                            <tr className="hover:bg-muted/20 transition-colors">
                              <td className="px-6 py-4 font-medium">admin</td>
                              <td className="px-6 py-4"><span className="bg-primary/10 text-primary px-2.5 py-1 rounded-full text-xs font-medium border border-primary/20">Admin</span></td>
                              <td className="px-6 py-4 text-right"><button className="text-primary hover:underline font-medium">Edit</button></td>
                            </tr>
                          </tbody>
                        </table>
                      </div>
                    </div>
                  )}
                </div>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

export default App
