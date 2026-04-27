import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { LinkBoardState, ColumnId } from '../types';

export const useLinkStore = create<LinkBoardState>()(persist((set) => ({
  links: [],
  addLink: (url, title, tags) => set((state) => ({
    links: [...state.links, { id: crypto.randomUUID(), url, title, tags, column: 'todo', createdAt: Date.now() }]
  })),
  moveLink: (id, column) => set((state) => ({
    links: state.links.map(l => l.id === id ? { ...l, column } : l)
  })),
  removeLink: (id) => set((state) => ({
    links: state.links.filter(l => l.id !== id)
  }))
}), { name: 'link-board-storage' }));