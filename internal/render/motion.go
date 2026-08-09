package render

import (
	"strings"

	"github.com/gopal-student21/draft/internal/design"
)

// cssMotion emits animation CSS: entrance transitions, hover transitions,
// loop keyframes and scrub/parallax rules. Skips emission entirely when the
// render is static (screenshots/PDF show the final state).
func cssMotion(t design.Tokens) string {
	var b strings.Builder
	b.WriteString(entranceCSS)
	b.WriteString(hoverCSS)
	b.WriteString(loopKeyframes)
	b.WriteString(scrubCSS)
	return b.String()
}

// entranceCSS: elements start hidden; .in-view transitions them to visible.
// Duration/delay come from inline CSS vars set per block.
const entranceCSS = `
.draft-enter { will-change: transform, opacity; }
.draft-enter[data-e-preset="fade-up"] { opacity: 0; transform: translateY(42px); }
.draft-enter[data-e-preset="fade-down"] { opacity: 0; transform: translateY(-42px); }
.draft-enter[data-e-preset="fade-left"] { opacity: 0; transform: translateX(42px); }
.draft-enter[data-e-preset="fade-right"] { opacity: 0; transform: translateX(-42px); }
.draft-enter[data-e-preset="zoom-in"] { opacity: 0; transform: scale(0.9); }
.draft-enter[data-e-preset="zoom-out"] { opacity: 0; transform: scale(1.08); }
.draft-enter[data-e-preset="rotate-in"] { opacity: 0; transform: rotateX(-40deg) scale(0.96); transform-origin: center top; }
.draft-enter[data-e-preset="fade-in"] { opacity: 0; }
.draft-enter.in-view {
  opacity: 1;
  transform: none;
  transition: opacity var(--e-dur, 0.7s) var(--e-ease, cubic-bezier(0.22,1,0.36,1)) var(--e-delay, 0s),
              transform var(--e-dur, 0.7s) var(--e-ease, cubic-bezier(0.22,1,0.36,1)) var(--e-delay, 0s);
}
.draft-enter-item { opacity: 0; transform: translateY(34px); }
.draft-enter-item.in-view { opacity: 1; transform: none; transition: opacity var(--e-dur,0.7s) var(--e-ease,cubic-bezier(0.22,1,0.36,1)) var(--stagger-delay,0s), transform var(--e-dur,0.7s) var(--e-ease,cubic-bezier(0.22,1,0.36,1)) var(--stagger-delay,0s); }
`

// hoverCSS: hover presets applied to cards/buttons/links with [data-h-preset].
const hoverCSS = `
[data-h-preset="lift"]:hover { transform: translateY(-6px); box-shadow: 0 24px 60px -22px rgba(0,0,0,0.55); }
[data-h-preset="grow"]:hover { transform: scale(1.05); }
[data-h-preset="glow"]:hover { box-shadow: 0 0 0 1px var(--accent), 0 10px 40px -10px var(--accent); }
[data-h-preset="shake"]:hover { animation: d-shake 0.5s var(--ease); }
@keyframes d-shake { 10%,90% { transform: translateX(-2px); } 20%,80% { transform: translateX(3px); } 30%,70% { transform: translateX(-4px); } 40%,60% { transform: translateX(4px); } 50% { transform: translateX(-2px); } }
`

// loopKeyframes: continuous animations for loop presets.
const loopKeyframes = `
@keyframes d-float { 0%,100% { transform: translateY(0); } 50% { transform: translateY(-12px); } }
@keyframes d-pulse { 0%,100% { opacity: 1; transform: scale(1); } 50% { opacity: 0.7; transform: scale(1.03); } }
@keyframes d-spin { from { transform: rotate(0); } to { transform: rotate(360deg); } }
@keyframes d-glow { 0%,100% { box-shadow: 0 0 0 0 color-mix(in srgb, var(--accent) 50%, transparent); } 50% { box-shadow: 0 0 34px 8px color-mix(in srgb, var(--accent) 60%, transparent); } }
@keyframes d-marquee { from { transform: translateX(0); } to { transform: translateX(-50%); } }
@keyframes d-wiggle { 0%,100% { transform: rotate(-2deg); } 50% { transform: rotate(2deg); } }
[data-l-preset="float"] { animation: d-float var(--e-dur,3s) ease-in-out infinite; }
[data-l-preset="pulse"] { animation: d-pulse var(--e-dur,2s) ease-in-out infinite; }
[data-l-preset="spin"] { animation: d-spin var(--e-dur,4s) linear infinite; }
[data-l-preset="glow"] { animation: d-glow var(--e-dur,2.4s) ease-in-out infinite; }
[data-l-preset="wiggle"] { animation: d-wiggle var(--e-dur,1.2s) ease-in-out infinite; }
[data-l-preset="marquee"] { display: inline-block; animation: d-marquee var(--e-dur,18s) linear infinite; }
`

// scrubCSS: scroll-parallax handled by JS setting --d-scrub on [data-scrub].
const scrubCSS = `
[data-scrub] { will-change: transform; }
[data-scrub] .draft-parallax-layer { transform: translate3d(0, var(--d-scrub, 0px), 0); }
[data-scrub-layer] { will-change: transform; }
`

// buildJS emits the runtime snippet: entrance observer, scrub scroll handler,
// tilt cards, and any three.js scene initialisers.
func buildJS(t design.Tokens, blocks []*design.Block) (string, bool) {
	needsThree := false
	for _, b := range blocks {
		if b.Type == design.BTScene3D {
			needsThree = true
			break
		}
	}
	var b strings.Builder
	b.WriteString(observerJS)
	if hasScrub(blocks) {
		b.WriteString(scrubJS)
	}
	if hasTilt(blocks) {
		b.WriteString(tiltJS)
	}
	if needsThree {
		b.WriteString(threeJS)
	}
	return b.String(), needsThree
}

const observerJS = `
(function(){
  if (document.documentElement.classList.contains('draft-static')) return;
  var blocks = document.querySelectorAll('.draft-enter, .draft-enter-stagger');
  var io = new IntersectionObserver(function(entries){
    entries.forEach(function(e){
      if (!e.isIntersecting) return;
      var el = e.target;
      if (el.classList.contains('draft-enter-stagger')) {
        var kids = Array.prototype.slice.call(el.children);
        kids.forEach(function(k, i){
          k.classList.add('draft-enter-item');
          k.style.setProperty('--stagger-delay', (i * (parseFloat(el.dataset.eStagger) || 0.1)) + 's');
        });
        requestAnimationFrame(function(){
          kids.forEach(function(k){ k.classList.add('in-view'); });
        });
      } else {
        el.classList.add('in-view');
      }
      io.unobserve(el);
    });
  }, { threshold: 0.15 });
  blocks.forEach(function(el){ io.observe(el); });
})();
`

const scrubJS = `
(function(){
  var els = document.querySelectorAll('[data-scrub]');
  if (!els.length) return;
  function update(){
    var vh = window.innerHeight;
    els.forEach(function(el){
      var r = el.getBoundingClientRect();
      var p = Math.max(0, Math.min(1, (vh - r.top) / (vh + r.height)));
      var speed = parseFloat(el.dataset.scrubSpeed || 0.25);
      var off = (p - 0.5) * 200 * speed;
      el.style.setProperty('--d-scrub', off + 'px');
      el.style.setProperty('--d-scrub-progress', p);
    });
  }
  window.addEventListener('scroll', update, { passive: true });
  update();
})();
`

const tiltJS = `
(function(){
  var cards = document.querySelectorAll('.draft-tilt');
  if (!cards.length) return;
  cards.forEach(function(card){
    card.addEventListener('mousemove', function(ev){
      var r = card.getBoundingClientRect();
      var px = (ev.clientX - r.left) / r.width - 0.5;
      var py = (ev.clientY - r.top) / r.height - 0.5;
      card.style.transform = 'perspective(900px) rotateY(' + (px * 14) + 'deg) rotateX(' + (-py * 14) + 'deg) translateZ(10px)';
    });
    card.addEventListener('mouseleave', function(){
      card.style.transform = '';
    });
  });
})();
`

func hasScrub(blocks []*design.Block) bool {
	for _, b := range blocks {
		if b.Type == design.BTParallax {
			return true
		}
	}
	return false
}

func hasTilt(blocks []*design.Block) bool {
	for _, b := range blocks {
		if b.Type == design.BTTilt3D {
			return true
		}
	}
	return false
}
