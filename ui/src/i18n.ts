import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';

const resources = {
    en: {
        translation: {
            "welcome": "Hello! I am EasyWebUI. How can I help you today?",
            "new_chat": "New Chat",
            "settings": "Settings",
            "type_message": "Type a message...",
            "agentic_mode_on": "Agentic Mode ON",
            "agentic_mode_off": "Agentic Mode OFF",
            "agent_working": "Agent is working on your task...",
            "describe_task": "Describe a complex coding task for the agent...",
            "model_builder": "Model Builder",
            "general": "General",
            "model_providers": "Model Providers",
            "documents_rag": "Documents & RAG",
            "plugins_tools": "Plugins & Tools",
            "user_management": "User Management",
            "advanced": "Advanced",
            "theme": "Theme",
            "system_prompt": "System Prompt",
            "default_model": "Default Model",
            "save_chat_history": "Save Chat History",
            "light_mode": "Light Mode",
            "dark_mode": "Dark Mode",
            "system_default": "System Default"
        }
    },
    es: {
        translation: {
            "welcome": "¡Hola! Soy EasyWebUI. ¿Cómo puedo ayudarte hoy?",
            "new_chat": "Nuevo Chat",
            "settings": "Ajustes",
            "type_message": "Escribe un mensaje...",
            "agentic_mode_on": "Modo Agente ACTIVADO",
            "agentic_mode_off": "Modo Agente DESACTIVADO",
            "agent_working": "El agente está trabajando en tu tarea...",
            "describe_task": "Describe una tarea de codificación compleja para el agente...",
            "model_builder": "Constructor de Modelos",
            "general": "General",
            "model_providers": "Proveedores de Modelos",
            "documents_rag": "Documentos y RAG",
            "plugins_tools": "Plugins y Herramientas",
            "user_management": "Gestión de Usuarios",
            "advanced": "Avanzado",
            "theme": "Tema",
            "system_prompt": "Prompt del Sistema",
            "default_model": "Modelo por Defecto",
            "save_chat_history": "Guardar Historial de Chat",
            "light_mode": "Modo Claro",
            "dark_mode": "Modo Oscuro",
            "system_default": "Por Defecto del Sistema"
        }
    },
    fr: {
        translation: {
            "welcome": "Bonjour ! Je suis EasyWebUI. Comment puis-je vous aider aujourd'hui ?",
            "new_chat": "Nouveau Chat",
            "settings": "Paramètres",
            "type_message": "Tapez un message...",
            "agentic_mode_on": "Mode Agent ACTIVÉ",
            "agentic_mode_off": "Mode Agent DÉSACTIVÉ",
            "agent_working": "L'agent travaille sur votre tâche...",
            "describe_task": "Décrivez une tâche de codage complexe pour l'agent...",
            "model_builder": "Créateur de Modèles",
            "general": "Général",
            "model_providers": "Fournisseurs de Modèles",
            "documents_rag": "Documents & RAG",
            "plugins_tools": "Plugins & Outils",
            "user_management": "Gestion des Utilisateurs",
            "advanced": "Avancé",
            "theme": "Thème",
            "system_prompt": "Prompt Système",
            "default_model": "Modèle par Défaut",
            "save_chat_history": "Enregistrer l'Historique",
            "light_mode": "Mode Clair",
            "dark_mode": "Mode Sombre",
            "system_default": "Système par Défaut"
        }
    }
};

i18n
    .use(initReactI18next)
    .init({
        resources,
        lng: localStorage.getItem('language') || 'en',
        fallbackLng: "en",
        interpolation: {
            escapeValue: false
        }
    });

export default i18n;
