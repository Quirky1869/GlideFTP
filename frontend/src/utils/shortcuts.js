// Every keyboard shortcut / mouse gesture of GlideFTP, shown by the F1 window
// (ShortcutsModal.svelte). Keep this list in sync when adding a shortcut.
// keys: tokens joined by "+" in the window; a token is an i18n key when it
// starts with "k" + uppercase (kEnter, kClick...), else shown as is.
export const SHORTCUT_GROUPS = [
  {
    title: 'scGroupNavigation',
    items: [
      { keys: [['↑'], ['↓']], label: 'scMove' },
      { keys: [['kEnter']], label: 'scOpen' },
      { keys: [['kBackspace']], label: 'scParent' },
      { keys: [['F5']], label: 'scRefresh' },
      { keys: [['Ctrl', 'F']], label: 'scSearch' },
    ],
  },
  {
    title: 'scGroupFiles',
    items: [
      { keys: [['Ctrl', 'A']], label: 'scSelectAll' },
      { keys: [['kSpace']], label: 'scPreview' },
      { keys: [['F2']], label: 'scRename' },
      { keys: [['kEnter'], ['kEsc']], label: 'scRenameDone' },
      { keys: [['kDelete']], label: 'scDelete' },
      { keys: [['kDeleteHold']], label: 'scHoldDelete' },
      { keys: [['Ctrl', 'C']], label: 'scCopy' },
      { keys: [['Ctrl', 'X']], label: 'scCut' },
      { keys: [['Ctrl', 'V']], label: 'scPaste' },
      { keys: [['Ctrl', 'kShift', 'N']], label: 'scNewFolder' },
    ],
  },
  {
    title: 'scGroupPanels',
    items: [
      { keys: [['Ctrl', 'O']], label: 'scCompare' },
      { keys: [['Ctrl', 'Y']], label: 'scSync' },
    ],
  },
  {
    title: 'scGroupApp',
    items: [
      { keys: [['Ctrl', 'kTab']], label: 'scNextTab' },
      { keys: [['Ctrl', 'kShift', 'kTab']], label: 'scPrevTab' },
      { keys: [['F1']], label: 'scShortcuts' },
      { keys: [['kEsc']], label: 'scClose' },
    ],
  },
  {
    title: 'scGroupMouse',
    items: [
      { keys: [['kDblClick']], label: 'scDblClick' },
      { keys: [['Ctrl', 'kClick']], label: 'scCtrlClick' },
      { keys: [['kShift', 'kClick']], label: 'scShiftClick' },
      { keys: [['kDragEmpty']], label: 'scRubberBand' },
      { keys: [['kDragOther']], label: 'scDragTransfer' },
      { keys: [['kDragFiles']], label: 'scDragFiles' },
      { keys: [['kClickPath']], label: 'scPathBar' },
      { keys: [['kRightClick']], label: 'scRightClick' },
    ],
  },
];
