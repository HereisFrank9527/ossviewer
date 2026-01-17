// OSSViewer 前端主要 JavaScript 文件

class OSSViewer {
    constructor() {
        this.currentProfile = null;
        this.objects = [];
        this.selectedObjects = new Set();
        this.currentPath = '/';
        this.isUploading = false;
        
        this.init();
    }

    // 初始化应用
    async init() {
        try {
            await this.loadConfig();
            await this.loadProfiles();
            await this.testConnection();
            this.bindEvents();
            this.showView('objects');
        } catch (error) {
            console.error('Failed to initialize app:', error);
            this.showNotification('初始化失败: ' + error.message, 'error');
        }
    }

    // 加载配置
    async loadConfig() {
        try {
            const response = await window.backend.LoadConfig();
            this.config = response;
            this.populateConfigForm();
        } catch (error) {
            console.error('Failed to load config:', error);
            throw error;
        }
    }

    // 加载配置档案
    async loadProfiles() {
        try {
            const profiles = await window.backend.GetProfiles();
            this.profiles = profiles || [];
            this.populateProfileSelector();
        } catch (error) {
            console.error('Failed to load profiles:', error);
            this.profiles = [];
            this.populateProfileSelector();
        }
    }

    // 测试连接
    async testConnection() {
        try {
            const result = await window.backend.TestConnection();
            if (result) {
                this.showStorageInfo();
                await this.loadObjects();
            } else {
                throw new Error('连接测试失败');
            }
        } catch (error) {
            console.error('Connection test failed:', error);
            this.showStorageInfo();
        }
    }

    // 绑定事件
    bindEvents() {
        // 导航事件
        document.querySelectorAll('.nav-link').forEach(link => {
            link.addEventListener('click', (e) => {
                e.preventDefault();
                const view = link.getAttribute('data-view');
                this.showView(view);
                this.setActiveNavLink(link);
            });
        });

        // 刷新按钮
        document.getElementById('refresh-btn').addEventListener('click', () => {
            this.loadObjects();
        });

        // 设置按钮
        document.getElementById('settings-btn').addEventListener('click', () => {
            this.showView('settings');
        });

        // 档案管理事件
        document.getElementById('profile-selector').addEventListener('change', (e) => {
            this.switchProfile(e.target.value);
        });

        document.getElementById('add-profile-btn').addEventListener('click', () => {
            this.showAddProfileModal();
        });

        document.getElementById('remove-profile-btn').addEventListener('click', () => {
            this.removeProfile();
        });

        document.getElementById('set-default-btn').addEventListener('click', () => {
            this.setDefaultProfile();
        });

        // 测试连接按钮
        document.getElementById('test-connection-btn').addEventListener('click', () => {
            this.testConnection();
        });

        // 对象列表事件
        document.getElementById('filter-btn').addEventListener('click', () => {
            this.filterObjects();
        });

        document.getElementById('prefix-input').addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                this.filterObjects();
            }
        });

        document.getElementById('upload-btn').addEventListener('click', () => {
            this.showView('upload');
        });

        document.getElementById('select-all').addEventListener('change', (e) => {
            this.toggleSelectAll(e.target.checked);
        });

        // 批量操作事件
        document.getElementById('batch-download-btn').addEventListener('click', () => {
            this.batchDownload();
        });

        document.getElementById('batch-delete-btn').addEventListener('click', () => {
            this.batchDelete();
        });

        document.getElementById('batch-cancel-btn').addEventListener('click', () => {
            this.clearSelection();
        });

        // 上传事件
        document.getElementById('select-files-btn').addEventListener('click', () => {
            document.getElementById('file-input').click();
        });

        document.getElementById('file-input').addEventListener('change', (e) => {
            this.handleFileSelect(e.target.files);
        });

        // 拖拽上传
        const uploadZone = document.getElementById('upload-zone');
        uploadZone.addEventListener('dragover', (e) => {
            e.preventDefault();
            uploadZone.classList.add('dragover');
        });

        uploadZone.addEventListener('dragleave', () => {
            uploadZone.classList.remove('dragover');
        });

        uploadZone.addEventListener('drop', (e) => {
            e.preventDefault();
            uploadZone.classList.remove('dragover');
            this.handleFileSelect(e.dataTransfer.files);
        });

        uploadZone.addEventListener('click', () => {
            document.getElementById('file-input').click();
        });

        // 设置表单事件
        document.getElementById('config-form').addEventListener('submit', (e) => {
            e.preventDefault();
            this.saveConfig();
        });

        document.getElementById('test-config-btn').addEventListener('click', () => {
            this.testConfig();
        });

        // 模态框事件
        document.querySelector('.modal-close').addEventListener('click', () => {
            this.hideModal();
        });

        document.getElementById('modal-cancel').addEventListener('click', () => {
            this.hideModal();
        });
    }

    // 显示视图
    showView(viewName) {
        // 隐藏所有视图
        document.querySelectorAll('.view').forEach(view => {
            view.classList.remove('active');
        });

        // 显示目标视图
        const targetView = document.getElementById(viewName + '-view');
        if (targetView) {
            targetView.classList.add('active');
        }
    }

    // 设置激活的导航链接
    setActiveNavLink(activeLink) {
        document.querySelectorAll('.nav-link').forEach(link => {
            link.classList.remove('active');
        });
        activeLink.classList.add('active');
    }

    // 填充配置档案选择器
    populateProfileSelector() {
        const selector = document.getElementById('profile-selector');
        selector.innerHTML = '';

        if (this.profiles.length === 0) {
            selector.innerHTML = '<option value="">无配置档案</option>';
            return;
        }

        this.profiles.forEach(profile => {
            const option = document.createElement('option');
            option.value = profile.name;
            option.textContent = profile.name + (profile.isDefault ? ' (默认)' : '');
            if (profile.isDefault) {
                option.selected = true;
            }
            selector.appendChild(option);
        });
    }

    // 切换配置档案
    async switchProfile(profileName) {
        if (!profileName) return;

        try {
            this.showProgress('正在切换档案...');
            await window.backend.SwitchProfile(profileName);
            await this.testConnection();
            this.showNotification('档案切换成功', 'success');
        } catch (error) {
            console.error('Failed to switch profile:', error);
            this.showNotification('档案切换失败: ' + error.message, 'error');
        } finally {
            this.hideProgress();
        }
    }

    // 显示添加档案模态框
    showAddProfileModal() {
        const modal = document.getElementById('modal');
        const modalTitle = document.getElementById('modal-title');
        const modalBody = document.getElementById('modal-body');

        modalTitle.textContent = '添加配置档案';
        modalBody.innerHTML = `
            <form id="add-profile-form">
                <div class="form-group">
                    <label for="profile-name">档案名称:</label>
                    <input type="text" id="profile-name" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="profile-access-key">AccessKey ID:</label>
                    <input type="text" id="profile-access-key" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="profile-secret-key">AccessKey Secret:</label>
                    <input type="password" id="profile-secret-key" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="profile-endpoint">Endpoint:</label>
                    <input type="text" id="profile-endpoint" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="profile-bucket">Bucket Name:</label>
                    <input type="text" id="profile-bucket" class="form-control" required>
                </div>
                <div class="form-group">
                    <label for="profile-region">Region (可选):</label>
                    <input type="text" id="profile-region" class="form-control">
                </div>
            </form>
        `;

        document.getElementById('modal-confirm').onclick = () => {
            this.addProfile();
        };

        modal.style.display = 'flex';
    }

    // 添加配置档案
    async addProfile() {
        const form = document.getElementById('add-profile-form');
        if (!form.checkValidity()) {
            form.reportValidity();
            return;
        }

        const profile = {
            name: document.getElementById('profile-name').value,
            accessKeyID: document.getElementById('profile-access-key').value,
            accessKeySecret: document.getElementById('profile-secret-key').value,
            endpoint: document.getElementById('profile-endpoint').value,
            bucketName: document.getElementById('profile-bucket').value,
            region: document.getElementById('profile-region').value,
            isDefault: false
        };

        try {
            await window.backend.AddProfile(JSON.stringify(profile));
            await this.loadProfiles();
            this.hideModal();
            this.showNotification('档案添加成功', 'success');
        } catch (error) {
            console.error('Failed to add profile:', error);
            this.showNotification('档案添加失败: ' + error.message, 'error');
        }
    }

    // 移除配置档案
    async removeProfile() {
        const selector = document.getElementById('profile-selector');
        const profileName = selector.value;
        if (!profileName) {
            this.showNotification('请选择要删除的档案', 'warning');
            return;
        }

        if (!confirm('确定要删除档案 "' + profileName + '" 吗？')) {
            return;
        }

        try {
            await window.backend.RemoveProfile(profileName);
            await this.loadProfiles();
            this.showNotification('档案删除成功', 'success');
        } catch (error) {
            console.error('Failed to remove profile:', error);
            this.showNotification('档案删除失败: ' + error.message, 'error');
        }
    }

    // 设置默认档案
    async setDefaultProfile() {
        const selector = document.getElementById('profile-selector');
        const profileName = selector.value;
        if (!profileName) {
            this.showNotification('请选择要设为默认的档案', 'warning');
            return;
        }

        try {
            await window.backend.SetDefaultProfile(profileName);
            await this.loadProfiles();
            this.showNotification('默认档案设置成功', 'success');
        } catch (error) {
            console.error('Failed to set default profile:', error);
            this.showNotification('设置默认档案失败: ' + error.message, 'error');
        }
    }

    // 显示存储信息
    async showStorageInfo() {
        try {
            const info = await window.backend.GetStorageInfo();
            const content = document.getElementById('storage-info-content');
            content.innerHTML = `
                <p><strong>类型:</strong> ${info.type || '未知'}</p>
                <p><strong>存储桶:</strong> ${info.bucket || '未设置'}</p>
                <p><strong>Endpoint:</strong> ${info.endpoint || '未设置'}</p>
                <p><strong>区域:</strong> ${info.region || '未设置'}</p>
            `;
        } catch (error) {
            console.error('Failed to get storage info:', error);
            document.getElementById('storage-info-content').innerHTML = '<p>获取存储信息失败</p>';
        }
    }

    // 加载对象列表
    async loadObjects() {
        try {
            const prefix = document.getElementById('prefix-input').value || '';
            const objects = await window.backend.ListObjects('', prefix);
            this.objects = objects;
            this.renderObjectsTable();
        } catch (error) {
            console.error('Failed to load objects:', error);
            this.showNotification('加载对象列表失败: ' + error.message, 'error');
        }
    }

    // 渲染对象表格
    renderObjectsTable() {
        const tbody = document.getElementById('objects-tbody');
        tbody.innerHTML = '';

        if (this.objects.length === 0) {
            tbody.innerHTML = `
                <tr>
                    <td colspan="6" class="empty-state">
                        <div class="empty-state-icon">📁</div>
                        <div class="empty-state-text">暂无对象</div>
                    </td>
                </tr>
            `;
            return;
        }

        this.objects.forEach((obj, index) => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td><input type="checkbox" data-key="${obj.key}" ${this.selectedObjects.has(obj.key) ? 'checked' : ''}></td>
                <td>
                    ${obj.isDir ? '📁' : '📄'} 
                    <span class="object-name">${this.getFileName(obj.key)}</span>
                </td>
                <td class="file-size">${this.formatFileSize(obj.size)}</td>
                <td>${this.formatDate(obj.lastModified)}</td>
                <td>${obj.contentType || '-'}</td>
                <td>
                    <button class="btn btn-small btn-primary" onclick="app.previewObject('${obj.key}')">预览</button>
                    <button class="btn btn-small btn-secondary" onclick="app.downloadObject('${obj.key}')">下载</button>
                    <button class="btn btn-small btn-danger" onclick="app.deleteObject('${obj.key}')">删除</button>
                </td>
            `;

            // 绑定复选框事件
            const checkbox = row.querySelector('input[type="checkbox"]');
            checkbox.addEventListener('change', (e) => {
                this.toggleObjectSelection(e.target.dataset.key, e.target.checked);
            });

            // 绑定点击目录事件
            if (obj.isDir) {
                const nameSpan = row.querySelector('.object-name');
                nameSpan.style.cursor = 'pointer';
                nameSpan.style.color = '#3498db';
                nameSpan.addEventListener('click', () => {
                    this.navigateToPath(obj.key);
                });
            }

            tbody.appendChild(row);
        });

        this.updateBatchActions();
    }

    // 切换对象选择
    toggleObjectSelection(key, selected) {
        if (selected) {
            this.selectedObjects.add(key);
        } else {
            this.selectedObjects.delete(key);
        }
        this.updateBatchActions();
    }

    // 切换全选
    toggleSelectAll(selected) {
        this.selectedObjects.clear();
        if (selected) {
            this.objects.forEach(obj => {
                this.selectedObjects.add(obj.key);
            });
        }

        // 更新所有复选框
        document.querySelectorAll('#objects-tbody input[type="checkbox"]').forEach(checkbox => {
            checkbox.checked = selected;
        });

        this.updateBatchActions();
    }

    // 更新批量操作栏
    updateBatchActions() {
        const batchActions = document.getElementById('batch-actions');
        const selectedCount = document.getElementById('selected-count');

        if (this.selectedObjects.size > 0) {
            batchActions.style.display = 'flex';
            selectedCount.textContent = `已选择 ${this.selectedObjects.size} 个项目`;
        } else {
            batchActions.style.display = 'none';
        }
    }

    // 清空选择
    clearSelection() {
        this.selectedObjects.clear();
        document.querySelectorAll('#objects-tbody input[type="checkbox"]').forEach(checkbox => {
            checkbox.checked = false;
        });
        document.getElementById('select-all').checked = false;
        this.updateBatchActions();
    }

    // 导航到指定路径
    navigateToPath(path) {
        this.currentPath = path.startsWith('/') ? path : '/' + path;
        document.getElementById('prefix-input').value = this.currentPath;
        this.loadObjects();
    }

    // 过滤对象
    filterObjects() {
        this.loadObjects();
    }

    // 预览对象
    async previewObject(key) {
        try {
            const url = await window.backend.GetObjectPreviewURL('', key);
            if (url) {
                window.open(url, '_blank');
            } else {
                this.showNotification('预览功能暂未实现', 'warning');
            }
        } catch (error) {
            console.error('Failed to preview object:', error);
            this.showNotification('预览失败: ' + error.message, 'error');
        }
    }

    // 下载对象
    async downloadObject(key) {
        try {
            const savePath = await window.backend.SelectFolder();
            if (savePath) {
                await window.backend.DownloadFile('', key, savePath);
                this.showNotification('下载已开始', 'success');
            }
        } catch (error) {
            console.error('Failed to download object:', error);
            this.showNotification('下载失败: ' + error.message, 'error');
        }
    }

    // 删除对象
    async deleteObject(key) {
        if (!confirm(`确定要删除 "${key}" 吗？`)) {
            return;
        }

        try {
            await window.backend.DeleteObject('', key);
            this.loadObjects();
            this.showNotification('对象删除成功', 'success');
        } catch (error) {
            console.error('Failed to delete object:', error);
            this.showNotification('删除失败: ' + error.message, 'error');
        }
    }

    // 批量下载
    async batchDownload() {
        try {
            const savePath = await window.backend.SelectFolder();
            if (savePath) {
                for (const key of this.selectedObjects) {
                    await window.backend.DownloadFile('', key, savePath);
                }
                this.clearSelection();
                this.showNotification('批量下载已开始', 'success');
            }
        } catch (error) {
            console.error('Failed to batch download:', error);
            this.showNotification('批量下载失败: ' + error.message, 'error');
        }
    }

    // 批量删除
    async batchDelete() {
        if (!confirm(`确定要删除选中的 ${this.selectedObjects.size} 个项目吗？`)) {
            return;
        }

        try {
            for (const key of this.selectedObjects) {
                await window.backend.DeleteObject('', key);
            }
            this.clearSelection();
            this.loadObjects();
            this.showNotification('批量删除成功', 'success');
        } catch (error) {
            console.error('Failed to batch delete:', error);
            this.showNotification('批量删除失败: ' + error.message, 'error');
        }
    }

    // 处理文件选择
    async handleFileSelect(files) {
        if (files.length === 0) return;

        this.isUploading = true;
        const uploadProgress = document.getElementById('upload-progress');
        const uploadFilesList = document.getElementById('upload-files-list');

        uploadProgress.style.display = 'block';
        uploadFilesList.innerHTML = '';

        for (const file of files) {
            await this.uploadFile(file);
        }

        this.isUploading = false;
        this.showNotification('上传完成', 'success');
    }

    // 上传文件
    async uploadFile(file) {
        const uploadFilesList = document.getElementById('upload-files-list');
        
        const fileItem = document.createElement('div');
        fileItem.className = 'upload-file-item';
        fileItem.innerHTML = `
            <div class="upload-file-info">
                <div class="upload-file-name">${file.name}</div>
                <div class="upload-file-size">${this.formatFileSize(file.size)}</div>
            </div>
            <div class="upload-progress-bar">
                <div class="upload-progress-fill" style="width: 0%"></div>
            </div>
            <div class="upload-status">等待中</div>
        `;

        uploadFilesList.appendChild(fileItem);

        try {
            const objectKey = this.currentPath + file.name;
            
            // 这里需要实现文件上传逻辑
            // 由于浏览器安全限制，需要通过 Wails 的文件 API 处理
            const filePath = await window.backend.SelectFile();
            if (filePath) {
                await window.backend.UploadFile('', objectKey, filePath);
                
                fileItem.querySelector('.upload-status').textContent = '成功';
                fileItem.querySelector('.upload-status').className = 'upload-status success';
            }
        } catch (error) {
            console.error('Failed to upload file:', error);
            fileItem.querySelector('.upload-status').textContent = '失败';
            fileItem.querySelector('.upload-status').className = 'upload-status error';
        }
    }

    // 填充配置表单
    populateConfigForm() {
        if (!this.config) return;

        document.getElementById('access-key-id').value = this.config.Aliyun?.accessKeyID || '';
        document.getElementById('access-key-secret').value = this.config.Aliyun?.accessKeySecret || '';
        document.getElementById('endpoint').value = this.config.Aliyun?.endpoint || '';
        document.getElementById('bucket-name').value = this.config.Aliyun?.bucketName || '';
        document.getElementById('security-token').value = this.config.Aliyun?.securityToken || '';
        document.getElementById('region').value = this.config.Aliyun?.region || '';
    }

    // 保存配置
    async saveConfig() {
        const config = {
            Aliyun: {
                accessKeyID: document.getElementById('access-key-id').value,
                accessKeySecret: document.getElementById('access-key-secret').value,
                endpoint: document.getElementById('endpoint').value,
                bucketName: document.getElementById('bucket-name').value,
                securityToken: document.getElementById('security-token').value,
                region: document.getElementById('region').value
            }
        };

        try {
            await window.backend.SaveConfig(JSON.stringify(config));
            this.showNotification('配置保存成功', 'success');
        } catch (error) {
            console.error('Failed to save config:', error);
            this.showNotification('配置保存失败: ' + error.message, 'error');
        }
    }

    // 测试配置
    async testConfig() {
        try {
            const config = {
                Aliyun: {
                    accessKeyID: document.getElementById('access-key-id').value,
                    accessKeySecret: document.getElementById('access-key-secret').value,
                    endpoint: document.getElementById('endpoint').value,
                    bucketName: document.getElementById('bucket-name').value,
                    securityToken: document.getElementById('security-token').value,
                    region: document.getElementById('region').value
                }
            };

            await window.backend.SaveConfig(JSON.stringify(config));
            await this.testConnection();
            this.showNotification('配置测试成功', 'success');
        } catch (error) {
            console.error('Failed to test config:', error);
            this.showNotification('配置测试失败: ' + error.message, 'error');
        }
    }

    // 显示进度
    showProgress(text) {
        const overlay = document.getElementById('progress-overlay');
        const textElement = document.getElementById('progress-text');
        textElement.textContent = text;
        overlay.style.display = 'flex';
    }

    // 隐藏进度
    hideProgress() {
        document.getElementById('progress-overlay').style.display = 'none';
    }

    // 显示模态框
    showModal(title, content, confirmText = '确定') {
        const modal = document.getElementById('modal');
        const modalTitle = document.getElementById('modal-title');
        const modalBody = document.getElementById('modal-body');

        modalTitle.textContent = title;
        modalBody.innerHTML = content;
        document.getElementById('modal-confirm').textContent = confirmText;
        modal.style.display = 'flex';
    }

    // 隐藏模态框
    hideModal() {
        document.getElementById('modal').style.display = 'none';
    }

    // 显示通知
    showNotification(message, type = 'info') {
        const notifications = document.getElementById('notifications');
        const notification = document.createElement('div');
        notification.className = `notification ${type}`;
        notification.textContent = message;

        notifications.appendChild(notification);

        // 3秒后自动移除
        setTimeout(() => {
            if (notification.parentNode) {
                notification.parentNode.removeChild(notification);
            }
        }, 3000);
    }

    // 工具方法：格式化文件大小
    formatFileSize(bytes) {
        if (bytes === 0) return '0 B';
        const k = 1024;
        const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
    }

    // 工具方法：格式化日期
    formatDate(dateString) {
        const date = new Date(dateString);
        return date.toLocaleString('zh-CN');
    }

    // 工具方法：获取文件名
    getFileName(key) {
        if (key.endsWith('/')) {
            return key.substring(0, key.length - 1);
        }
        const parts = key.split('/');
        return parts[parts.length - 1];
    }
}

// 初始化应用
let app;
document.addEventListener('DOMContentLoaded', () => {
    app = new OSSViewer();
});