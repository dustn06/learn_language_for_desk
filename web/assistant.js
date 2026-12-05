(() => {
  const history = [];
  const $ = (selector, root = document) => root.querySelector(selector);

  function createWidget() {
    const launcher = document.createElement('button');
    launcher.className = 'assistant-launcher';
    launcher.type = 'button';
    launcher.setAttribute('aria-label', 'Mở trợ lý AI học ngoại ngữ');
    launcher.innerHTML = '<span class="assistant-spark">✦</span><span>Hỏi trợ lý AI</span>';

    const backdrop = document.createElement('div');
    backdrop.className = 'assistant-backdrop';
    backdrop.innerHTML = `
      <section class="assistant-panel" role="dialog" aria-modal="true" aria-labelledby="assistant-title">
        <header class="assistant-header">
          <span class="assistant-avatar">✦</span>
          <div class="assistant-head-copy"><strong id="assistant-title">Gia sư Lingua AI</strong><small>Giải thích từ vựng, ngữ pháp và câu trả lời</small></div>
          <button class="assistant-close" type="button" aria-label="Đóng trợ lý">×</button>
        </header>
        <div class="assistant-status" role="status">Đang kiểm tra cấu hình trợ lý…</div>
        <div class="assistant-messages" aria-live="polite"></div>
        <div class="assistant-suggestions">
          <button class="assistant-suggestion" type="button">Giải thích câu này</button>
          <button class="assistant-suggestion" type="button">Cho tôi ví dụ mới</button>
          <button class="assistant-suggestion" type="button">Lập kế hoạch học 10 phút</button>
        </div>
        <form class="assistant-compose">
          <textarea maxlength="3000" rows="1" placeholder="Hỏi về từ vựng, ngữ pháp…" aria-label="Tin nhắn cho trợ lý AI"></textarea>
          <button class="assistant-send" type="submit" aria-label="Gửi tin nhắn">↑</button>
        </form>
        <div class="assistant-footnote">AI có thể trả lời chưa chính xác. Không gửi mật khẩu hoặc dữ liệu cá nhân.</div>
      </section>`;
    document.body.append(launcher, backdrop);

    const panel = $('.assistant-panel', backdrop);
    const status = $('.assistant-status', panel);
    const messages = $('.assistant-messages', panel);
    const form = $('.assistant-compose', panel);
    const input = $('textarea', form);
    const send = $('.assistant-send', form);

    function addMessage(role, text, isError = false) {
      const bubble = document.createElement('div');
      bubble.className = `assistant-message ${role}${isError ? ' error' : ''}`;
      bubble.textContent = text;
      messages.appendChild(bubble);
      messages.scrollTop = messages.scrollHeight;
      return bubble;
    }

    async function checkStatus() {
      try {
        const response = await fetch('/api/assistant/status');
        const result = await response.json();
        if (result.enabled) {
          status.textContent = 'Đang hoạt động · Hãy hỏi bằng tiếng Việt hoặc ngôn ngữ bạn đang học.';
          status.classList.add('ready');
          if (!messages.children.length) addMessage('bot', 'Xin chào! Mình có thể giải thích ngữ pháp, gợi ý ví dụ, sửa câu và giúp bạn lên kế hoạch học. Bạn muốn bắt đầu từ đâu?');
        } else {
          status.textContent = 'Chưa cấu hình AI_API_KEY. Quản trị viên cần đặt khóa trong biến môi trường rồi khởi động lại ứng dụng.';
        }
      } catch (_) {
        status.textContent = 'Không kiểm tra được trạng thái AI. Hãy chắc chắn ứng dụng đang chạy và thử tải lại.';
      }
    }

    async function sendMessage(text) {
      const content = text.trim();
      if (!content || send.disabled) return;
      addMessage('user', content);
      history.push({ role: 'user', content });
      input.value = '';
      send.disabled = true;
      const typing = document.createElement('div');
      typing.className = 'assistant-typing';
      typing.textContent = 'Gia sư đang suy nghĩ…';
      messages.appendChild(typing);
      messages.scrollTop = messages.scrollHeight;
      try {
        const response = await fetch('/api/assistant/chat', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            language: $('#language-select')?.value || 'en',
            messages: history.slice(-12),
          }),
        });
        const result = await response.json().catch(() => ({}));
        typing.remove();
        if (!response.ok) throw new Error(result.error || 'Không gửi được câu hỏi. Hãy thử lại.');
        const answer = String(result.answer || '').trim();
        if (!answer) throw new Error('Trợ lý chưa tạo câu trả lời. Hãy thử hỏi lại.');
        addMessage('bot', answer);
        history.push({ role: 'assistant', content: answer });
        if (history.length > 12) history.splice(0, history.length - 12);
      } catch (error) {
        typing.remove();
        addMessage('bot', error.message || 'Có lỗi kết nối. Hãy thử lại sau.', true);
        // Keep failed user prompt in the visible UI but don't resend it as stale history.
        history.pop();
      } finally {
        send.disabled = false;
        input.focus();
      }
    }

    launcher.addEventListener('click', () => {
      backdrop.classList.add('open');
      input.focus();
      checkStatus();
    });
    $('.assistant-close', panel).addEventListener('click', () => backdrop.classList.remove('open'));
    backdrop.addEventListener('click', event => {
      if (event.target === backdrop) backdrop.classList.remove('open');
    });
    document.addEventListener('keydown', event => {
      if (event.key === 'Escape') backdrop.classList.remove('open');
    });
    form.addEventListener('submit', event => {
      event.preventDefault();
      sendMessage(input.value);
    });
    input.addEventListener('keydown', event => {
      if (event.key === 'Enter' && !event.shiftKey) {
        event.preventDefault();
        form.requestSubmit();
      }
    });
    $$('.assistant-suggestion', panel).forEach(button => button.addEventListener('click', () => sendMessage(button.textContent)));
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', createWidget);
  else createWidget();
})();
