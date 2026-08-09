package render

const cssResponsive = `
@media (max-width: 900px) {
  .draft-grid-3, .draft-grid-4 { grid-template-columns: repeat(2, 1fr); }
  .draft-nav-links { display: none; }
  .draft-block { padding: 3.4rem var(--gutter); }
  .draft-footer { flex-direction: column; }
}
@media (max-width: 560px) {
  .draft-grid-3, .draft-grid-4 { grid-template-columns: 1fr; }
  .draft-btns { flex-direction: column; }
  .draft-btn { text-align: center; }
}
`
