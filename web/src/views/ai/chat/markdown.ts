import { marked } from 'marked';
import DOMPurify from 'dompurify';
import hljs from 'highlight.js';

// marked 配置: 代码块 highlight.js 高亮
marked.setOptions({
  gfm: true,
  breaks: true
});

const renderer = new marked.Renderer();
renderer.code = ({ text, lang }: { text: string; lang?: string }) => {
  const language = lang && hljs.getLanguage(lang) ? lang : 'plaintext';
  let highlighted: string;
  try {
    highlighted = hljs.highlight(text, { language }).value;
  } catch {
    highlighted = hljs.highlightAuto(text).value;
  }
  const langLabel = lang || 'text';
  return `<div class="md-code-block">
    <div class="md-code-header"><span>${langLabel}</span><button class="md-code-copy" data-code="${encodeURIComponent(text)}">copy</button></div>
    <pre><code class="hljs language-${langLabel}">${highlighted}</code></pre>
  </div>`;
};
marked.use({ renderer });

/** Markdown -> 安全 HTML (流式友好: 未闭合语法按已渲染内容尽力渲染, 打字机效果由前端逐字追加触发) */
export function renderMarkdown(text: string): string {
  if (!text) return '';
  const html = marked.parse(text, { async: false }) as string;
  return DOMPurify.sanitize(html, {
    ADD_ATTR: ['data-code'],
    FORBID_TAGS: ['style', 'iframe', 'form'],
    FORBID_ATTR: ['onerror', 'onclick', 'onload']
  });
}

/** 判断文本是否含 Markdown 语法 (纯文本直接渲染避免样式开销) */
export function looksLikeMarkdown(text: string): boolean {
  if (!text) return false;
  return /(^|\n)\s{0,3}#{1,6}\s|```|\*\*[^*]+\*\*|(^|\n)\s{0,3}[-*+]\s|\[[^\]]*\]\([^)]*\)|^\s{0,3}>\s|\|\S+\|/m.test(
    text
  );
}
