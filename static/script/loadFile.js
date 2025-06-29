document.addEventListener('DOMContentLoaded', function() {
    // Загрузка списка файлов
    loadFileList();

    // Обработчик выбора файлов
    document.getElementById('files').addEventListener('change', function(e) {
        const filePreview = document.getElementById('filePreview');
        filePreview.innerHTML = '';
        
        if (this.files.length > 0) {
            const fileList = document.createElement('ul');
            fileList.className = 'file-list-preview';
            
            Array.from(this.files).forEach(file => {
                const item = document.createElement('li');
                item.textContent = `${file.name} (${formatFileSize(file.size)})`;
                fileList.appendChild(item);
            });
            
            filePreview.appendChild(fileList);
            filePreview.appendChild(document.createElement('p')).textContent = 
                `Total: ${this.files.length} file(s) selected`;
        }
    });

    // Обработчик формы
    document.getElementById('uploadForm').addEventListener('submit', async function(e) {
        e.preventDefault();
        
        const filesInput = document.getElementById('files');
        if (filesInput.files.length === 0) {
            showMessage('Please select at least one file', 'error');
            return;
        }

        showMessage('Uploading files...', 'info');
        
        try {
            const formData = new FormData(this);
            const response = await fetch('/uploads', {
                method: 'POST',
                body: formData
            });

            const result = await response.json();
            
            if (response.ok || response.status === 206) {
                showMessage(result.message, 'success');
                loadFileList();
                
                // Очищаем превью после успешной загрузки
                document.getElementById('filePreview').innerHTML = '';
                document.getElementById('uploadForm').reset();
            } else {
                showMessage(result.message || 'Error uploading files', 'error');
            }
        } catch (error) {
            console.error('Upload error:', error);
            showMessage('Failed to upload files', 'error');
        }
    });
});

function showMessage(text, type) {
    const messageEl = document.getElementById('message');
    messageEl.textContent = text;
    messageEl.className = `message ${type}`;
    messageEl.classList.remove('hidden');
    
    setTimeout(() => {
        messageEl.classList.add('hidden');
    }, 5000);
}

async function loadFileList() {
    try {
        const response = await fetch('/files');
        if (!response.ok) throw new Error('Failed to load files');
        
        const files = await response.json();
        const container = document.getElementById('fileListContainer');
        
        if (files.length === 0) {
            container.innerHTML = '<p>No files uploaded yet</p>';
            return;
        }
        
        let html = '<ul class="uploaded-files">';
        files.forEach(file => {
            html += `<li>${file.name} (${formatFileSize(file.size)})</li>`;
        });
        html += '</ul>';
        
        container.innerHTML = html;
    } catch (error) {
        console.error('Error loading file list:', error);
        document.getElementById('fileListContainer').innerHTML = 
            '<p class="error">Error loading files</p>';
    }
}

function formatFileSize(bytes) {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}