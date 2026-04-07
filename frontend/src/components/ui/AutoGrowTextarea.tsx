// components/AutoGrowTextarea.tsx
import React, { useRef, useEffect, ChangeEvent } from 'react';

interface Props {
    placeholder?: string;
    value?: string;
    onChange?: (value: string) => void;
    maxLength?: number;
}

const AutoGrowTextarea: React.FC<Props> = ({
    placeholder = '输入内容...',
    value = '',
    onChange,
    maxLength,
}) => {
    const textareaRef = useRef<HTMLTextAreaElement>(null);

    const adjustHeight = () => {
        const ta = textareaRef.current;
        if (ta) {
            ta.style.height = 'auto';
            ta.style.height = `${ta.scrollHeight}px`;
        }
    };

    useEffect(() => {
        adjustHeight();
    }, [value]);  // value 变化时自动调整

    const handleChange = (e: ChangeEvent<HTMLTextAreaElement>) => {
        adjustHeight();
        onChange?.(e.target.value);
    };

    return (
        <textarea
            ref={textareaRef}
            value={value}
            onChange={handleChange}
            placeholder={placeholder}
            maxLength={maxLength}
            rows={7}                  // 初始一行
            style={{
                width: '100%',
                minHeight: '40px',
                padding: '8px',
                fontSize: '16px',
                border: '1px solid #ddd',
                borderRadius: '4px',
                resize: 'none',         // 禁止手动拉伸
                overflow: 'hidden',
            }}
        />
    );
};

export default AutoGrowTextarea;