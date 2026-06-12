<script>
  import { onMount, tick } from 'svelte';

  // State Management
  let username = '';
  let isJoined = false;
  let inputMessage = '';
  let messages = [];

  /** @type {WebSocket | null} */
  let socket = null;
  let chatWindow;

  // Auto-scroll utility
  async function scrollToBottom() {
    await tick();
    if (chatWindow) {
      chatWindow.scrollTop = chatWindow.scrollHeight;
    }
  }

  function joinChat() {
    if (!username.trim()) return;

    // Connect to the Go backend WebSocket port
    socket = new WebSocket('ws://localhost:8080/ws');

    socket.onopen = () => {
      isJoined = true;
      console.log('SYSTEM // connection established');
    };

    socket.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        messages = [...messages, msg];
        scrollToBottom();
      } catch (err) {
        console.error('SYSTEM // JSON parse error:', err);
      }
    };

    socket.onclose = () => {
      console.log('SYSTEM // connection terminated');
      isJoined = false;
      messages = [...messages, { sender: 'System', content: 'Connection failure detected.' }];
      scrollToBottom();
    };

    socket.onerror = (error) => {
      console.error('SYSTEM // WS error:', error);
    };
  }

  function sendMessage() {
    if (!inputMessage.trim() || !socket) return;

    const payload = {
      sender: username,
      content: inputMessage.trim()
    };

    socket.send(JSON.stringify(payload));
    inputMessage = '';
  }

  function handleKeydown(event, action) {
    if (event.key === 'Enter') {
      action();
    }
  }
</script>

<main class="app-container">
  <div class="scanlines"></div>

  {#if !isJoined}
    <div class="join-screen">
      <div class="header-block">
        <span class="sub-header">PROG // [_B0UNC3R_]</span>
        <h1 class="glitch-title" data-text="BOUNCER">BOUNCER</h1>
        <span class="glitch-title slash" data-text="///">///</span>
      </div>

      <p class="description">Activate interface link. Input operator designation to proceed.</p>

      <div class="input-group">
        <label for="username">Operator Designation</label>
        <div class="ni-input-wrapper">
          <input
            id="username"
            type="text"
            bind:value={username}
            placeholder="[Unit_ID]..."
            on:keydown={(e) => handleKeydown(e, joinChat)}
            maxlength="20"
          />
          <div class="input-line"></div>
        </div>
      </div>

      <div class="button-wrapper">
        <button class="ni-button" on:click={joinChat}>Initialize Link</button>
      </div>
    </div>
  {:else}
    <div class="chat-container">
      <header class="chat-header">
        <div class="status-block">
          <span class="active-status"></span>
          <span class="header-label">Terminal Active</span>
        </div>
        <div class="designation-block">
          <h2>/UNIT // [<span class="highlight">{username}</span>]</h2>
        </div>
        <div class="decoration"></div>
      </header>

      <div class="chat-window" bind:this={chatWindow}>
        {#each messages as msg}
          <div class="message-line" class:is-system={msg.sender === 'System'}>
            <div class="msg-meta">
              <span class="timestamp">[ {new Date().toLocaleTimeString('en-US', {hour12: false})} ]</span>
              <span class="sender">{msg.sender}</span>
            </div>
            <div class="msg-content">
              <p>{msg.content}</p>
            </div>
          </div>
        {/each}
      </div>

      <div class="input-area">
        <div class="ni-input-wrapper">
          <input
            type="text"
            bind:value={inputMessage}
            placeholder="Input data... (500 chars max)"
            on:keydown={(e) => handleKeydown(e, sendMessage)}
            maxlength="500"
          />
          <div class="input-line"></div>
        </div>
        <button class="ni-button send" on:click={sendMessage}>Submit</button>
      </div>
    </div>
  {/if}
</main>

<style>
  .app-container {
    position: relative;
    display: flex;
    justify-content: center;
    align-items: center;
    height: 100vh;
    padding: 24px;
    box-sizing: border-box;
    overflow: hidden;
  }

  /* --- Components: Input Fields & Lines --- */
  .ni-input-wrapper {
    position: relative;
    width: 100%;
  }

  input[type="text"] {
    width: 100%;
    padding: 10px 14px;
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    color: var(--text-primary);
    font-family: var(--font-main);
    font-weight: 300;
    font-size: 0.95rem;
    box-sizing: border-box;
    border-radius: 0;
    outline: none;
    transition: background 0.2s, border-color 0.2s;
  }

  input[type="text"]:focus {
    background: #fff;
    border-color: var(--border-hard);
  }

  input[type="text"]::placeholder {
    color: #a3a195;
    text-transform: uppercase;
    font-size: 0.8rem;
    letter-spacing: 0.1em;
  }

  .input-line {
    position: absolute;
    bottom: -4px; left: 0;
    height: 1px;
    background: var(--divider-line);
    width: 100%;
    transform: scaleX(0);
    transition: transform 0.3s ease;
  }

  input[type="text"]:focus + .input-line {
    transform: scaleX(1);
    background: var(--accent-red);
  }

  /* --- Components: NieR Button (Desaturated Red) --- */
  .ni-button {
    position: relative;
    padding: 10px 20px;
    background-color: var(--accent-red);
    color: var(--bg-panel);
    border: none;
    font-family: var(--font-main);
    font-weight: 700;
    text-transform: uppercase;
    font-size: 0.8rem;
    letter-spacing: 0.15em;
    cursor: pointer;
    border-radius: 0;
    transition: background-color 0.2s;
    overflow: hidden;
  }

  .ni-button:hover {
    background-color: #ac2e2f;
  }

  .ni-button::before {
    content: '<';
    position: absolute;
    left: 8px;
    opacity: 0.4;
  }

  .ni-button::after {
    content: '/';
    position: absolute;
    right: 8px;
    opacity: 0.4;
  }

  /* --- JOIN SCREEN PROTOCOL --- */
  .join-screen {
    position: relative;
    background: var(--bg-main-trans);
    padding: 48px;
    border: 1px solid var(--border-hard);
    width: 100%;
    max-width: 480px;
    box-shadow: 0 0 0 1px var(--border-subtle), 20px 20px 0 -1px rgba(0,0,0,0.05);
  }

  .header-block {
    margin-bottom: 24px;
    padding-bottom: 16px;
    border-bottom: 2px solid var(--border-hard);
  }

  .sub-header {
    display: block;
    font-size: 0.75rem;
    color: var(--text-secondary);
    text-transform: uppercase;
    letter-spacing: 0.2em;
    margin-bottom: 4px;
    font-weight: 300;
  }

  .description {
    color: var(--text-secondary);
    font-size: 0.9rem;
    line-height: 1.6;
    margin-bottom: 40px;
    font-weight: 300;
  }

  .input-group {
    margin-bottom: 48px;
  }

  .input-group label {
    display: block;
    text-transform: uppercase;
    font-size: 0.7rem;
    letter-spacing: 0.15em;
    font-weight: 700;
    color: var(--border-hard);
    margin-bottom: 8px;
  }

  .button-wrapper {
    display: flex;
    justify-content: flex-end;
  }

  /* --- CHAT TERMINAL --- */
  .chat-container {
    display: flex;
    flex-direction: column;
    width: 100%;
    max-width: 1000px;
    height: 85vh;
    background: var(--bg-main-trans);
    border: 1px solid var(--border-hard);
    box-shadow: 0 0 0 1px var(--border-subtle);
  }

  .chat-header {
    display: grid;
    grid-template-columns: auto 1fr auto;
    align-items: center;
    padding: 10px 20px;
    border-bottom: 1px solid var(--border-hard);
    background: var(--bg-panel);
  }

  .status-block {
    display: flex;
    align-items: center;
    padding-right: 20px;
    border-right: 1px solid var(--divider-line);
  }

  .active-status {
    width: 6px; height: 6px;
    background: var(--accent-red);
    margin-right: 10px;
    display: inline-block;
  }

  .header-label {
    text-transform: uppercase;
    font-size: 0.75rem;
    font-weight: 300;
    letter-spacing: 0.1em;
    color: var(--text-secondary);
  }

  .designation-block {
    padding-left: 20px;
  }

  .chat-header h2 {
    margin: 0;
    font-size: 0.95rem;
    font-weight: 300;
    color: var(--text-primary);
    text-transform: uppercase;
  }

  .designation-block h2::before {
    content: '[ ';
    color: var(--divider-line);
  }

  .designation-block h2::after {
    content: ' ]';
    color: var(--divider-line);
  }

  .highlight {
    color: var(--accent-red);
    font-weight: 700;
  }

  .chat-window {
    flex: 1;
    padding: 24px;
    overflow-y: auto;
    background-color: var(--bg-panel);
    display: flex;
    flex-direction: column;
    gap: 16px;
    scrollbar-width: thin;
    scrollbar-color: var(--border-hard) var(--border-subtle);
  }

  .chat-window::-webkit-scrollbar {
    width: 4px;
  }
  .chat-window::-webkit-scrollbar-track {
    background: var(--bg-main);
  }
  .chat-window::-webkit-scrollbar-thumb {
    background: var(--border-hard);
    border-radius: 0;
  }

  .message-line {
    display: flex;
    flex-direction: column;
    padding-bottom: 12px;
    border-bottom: 1px solid var(--divider-line);
    opacity: 0.9;
    transition: opacity 0.2s;
  }

  .message-line:hover {
    opacity: 1;
    background: rgba(255, 255, 255, 0.1);
  }

  .msg-meta {
    display: flex;
    align-items: center;
    font-size: 0.7rem;
    letter-spacing: 0.1em;
    margin-bottom: 6px;
    text-transform: uppercase;
  }

  .timestamp {
    color: var(--divider-line);
    margin-right: 12px;
    font-weight: 300;
  }

  .sender {
    color: var(--text-primary);
    font-weight: 700;
  }

  .msg-content {
    color: var(--text-primary);
    font-size: 0.95rem;
    line-height: 1.5;
    word-break: break-word;
    font-weight: 300;
  }

  .msg-content p {
    margin: 0;
  }

  .message-line.is-system {
    border-bottom-color: var(--accent-red);
  }

  .message-line.is-system .sender {
    color: var(--accent-red);
  }

  .message-line.is-system .msg-content {
    color: var(--accent-red);
    font-weight: 700;
    text-transform: uppercase;
    font-size: 0.8rem;
  }

  .input-area {
    display: flex;
    align-items: center;
    padding: 16px 20px;
    background: var(--bg-panel);
    border-top: 1px solid var(--border-hard);
    gap: 16px;
  }

  .input-area .ni-input-wrapper {
    flex: 1;
  }

  .ni-button.send {
    padding: 10px 24px;
    font-size: 0.75rem;
  }
</style>
