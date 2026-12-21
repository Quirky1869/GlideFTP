// Every keyboard shortcut / mouse gesture of GlideFTP, shown by the F1 window
// (ShortcutsModal.svelte). Keep this list in sync when adding a shortcut.
// keys: tokens joined by "+" in the window, combos separated by "/"; a token
// is an i18n key when it starts with "k" + uppercase (kEnter, kClick...),
// else shown as is. desc: optional grey line under the label. A mouse group
// shows its tokens as accent pills; stack: the pill goes under the label
// (long gestures). col: column of the group in the window (1-3).
export const SHORTCUT_GROUPS = [
  {
    title: 'scGroupNavigation',
    col: 1,
    items: [
      { keys: [['↑'], ['↓']], label: 'scMove' },
      { keys: [['kEnter']], label: 'scOpen' },
      { keys: [['kBackspace']], label: 'scParent' },
      { keys: [['F5']], label: 'scRefresh' },
      { keys: [['Ctrl', 'F']], label: 'scSearch' },
    ],
  },
  {
    title: 'scGroupPanels',
    col: 1,
    items: [
      { keys: [['Ctrl', 'O']], label: 'scCompare' },
      { keys: [['Ctrl', 'Y']], label: 'scSync' },
    ],
  },
  {
    title: 'scGroupApp',
    col: 1,
    items: [
      { keys: [['Ctrl', 'kTab']], label: 'scNextTab' },
      { keys: [['Ctrl', 'kShift', 'kTab']], label: 'scPrevTab' },
      { keys: [['Ctrl', 'W']], label: 'scCloseTab' },
      { keys: [['Ctrl', 'S']], label: 'scSites' },
      { keys: [['Ctrl', 'J']], label: 'scQueue' },
      { keys: [['Ctrl', ',']], label: 'scSettings' },
      { keys: [['Ctrl', 'Z']], label: 'scUndo' },
      { keys: [['F1']], label: 'scShortcuts' },
      { keys: [['kEsc']], label: 'scClose' },
    ],
  },
  {
    title: 'scGroupFiles',
    col: 2,
    items: [
      { keys: [['Ctrl', 'A']], label: 'scSelectAll' },
      { keys: [['kSpace']], label: 'scPreview', desc: 'scPreviewDesc' },
      { keys: [['F2']], label: 'scRename' },
      { keys: [['kEnter'], ['kEsc']], label: 'scRenameDone' },
      { keys: [['kDelete']], label: 'scDelete' },
      { keys: [['kDeleteHold']], label: 'scHoldDelete', desc: 'scHoldDeleteDesc' },
      { keys: [['Ctrl', 'C']], label: 'scCopy' },
      { keys: [['Ctrl', 'X']], label: 'scCut' },
      { keys: [['Ctrl', 'V']], label: 'scPaste', desc: 'scPasteDesc' },
      { keys: [['Ctrl', 'kShift', 'N']], label: 'scNewFolder' },
    ],
  },
  {
    title: 'scGroupMouse',
    col: 3,
    mouse: true,
    items: [
      { keys: [['kDblClick']], label: 'scDblClick' },
      { keys: [['Ctrl', 'kClick']], label: 'scCtrlClick' },
      { keys: [['kShift', 'kClick']], label: 'scShiftClick' },
      { keys: [['kDragEmpty']], label: 'scRubberBand', stack: true },
      { keys: [['kDragOther']], label: 'scDragTransfer', stack: true },
      { keys: [['kDragFolder']], label: 'scDragMove', desc: 'scDragMoveDesc', stack: true },
      { keys: [['kDragFiles']], label: 'scDragFiles', desc: 'scDragFilesDesc', stack: true },
      { keys: [['kClickPath']], label: 'scPathBar', desc: 'scPathBarDesc' },
      { keys: [['kRightClick']], label: 'scRightClick' },
    ],
  },
];
