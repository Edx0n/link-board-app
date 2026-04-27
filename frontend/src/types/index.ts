export type ColumnId = 'todo' | 'reading' | 'done';
export interface LinkItem {
  id: string;
  url: string;
  title: string;
  column: ColumnId;
  tags: string[];
  createdAt: number;
}
export interface LinkBoardState {
  links: LinkItem[];
  addLink: (url: string, title: string, tags: string[]) => void;
  moveLink: (id: string, column: ColumnId) => void;
  removeLink: (id: string) => void;
}