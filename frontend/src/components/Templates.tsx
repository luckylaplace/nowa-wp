/**
 * Template type - matches the Go `templates.Template` struct.
 */
export interface Template {
    id: string;
    name: string;
    description: string;
    plugins: string[];
    theme: string;
    thumbnail: string;
}
