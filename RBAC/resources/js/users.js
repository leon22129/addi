/**
 * TTEC miniRBAC - Users Maintenance JavaScript
 * This file handles the functionality for the Users maintenance page.
 */

document.addEventListener('DOMContentLoaded', function() {
    // DOM Elements - Users
    const usersTableBody = document.getElementById('usersTableBody');
    const addUserBtn = document.getElementById('addUserBtn');
    const userModal = document.getElementById('userModal');
    const userModalTitle = document.getElementById('userModalTitle');
    const userForm = document.getElementById('userForm');
    const userIdInput = document.getElementById('userId');
    const usernameInput = document.getElementById('username');
    const emailAddressInput = document.getElementById('emailAddress');
    const passwordInput = document.getElementById('password');
    const permissionsInput = document.getElementById('permissions');
    const closeUserModalBtn = document.getElementById('closeUserModalBtn');
    const cancelUserBtn = document.getElementById('cancelUserBtn');
    const deleteUserModal = document.getElementById('deleteUserModal');
    const closeDeleteUserModalBtn = document.getElementById('closeDeleteUserModalBtn');
    const cancelDeleteUserBtn = document.getElementById('cancelDeleteUserBtn');
    const confirmDeleteUserBtn = document.getElementById('confirmDeleteUserBtn');

    // DOM Elements - User Details
    const userDetailsSection = document.getElementById('userDetailsSection');
    const userDetailsTitle = document.getElementById('userDetailsTitle');
    const userDetailsTableBody = document.getElementById('userDetailsTableBody');
    const addUserDetailBtn = document.getElementById('addUserDetailBtn');
    const closeUserDetailsBtn = document.getElementById('closeUserDetailsBtn');
    const userDetailModal = document.getElementById('userDetailModal');
    const userDetailModalTitle = document.getElementById('userDetailModalTitle');
    const userDetailForm = document.getElementById('userDetailForm');
    const userDetailIdInput = document.getElementById('userDetailId');
    const userDetailUserIdInput = document.getElementById('userDetailUserId');
    const detailTypeSelect = document.getElementById('detailType');
    const detailIdSelect = document.getElementById('detailId');
    const actionSelect = document.getElementById('action');
    const permissionInput = document.getElementById('permission');
    const closeUserDetailModalBtn = document.getElementById('closeUserDetailModalBtn');
    const cancelUserDetailBtn = document.getElementById('cancelUserDetailBtn');
    const deleteUserDetailModal = document.getElementById('deleteUserDetailModal');
    const closeDeleteUserDetailModalBtn = document.getElementById('closeDeleteUserDetailModalBtn');
    const cancelDeleteUserDetailBtn = document.getElementById('cancelDeleteUserDetailBtn');
    const confirmDeleteUserDetailBtn = document.getElementById('confirmDeleteUserDetailBtn');

    // State variables
    let currentUserId = null;
    let currentUserDetailId = null;
    let pages = []; // Will store all pages for the dropdown
    let roles = []; // Will store all roles for the dropdown

    // Initialize the page
    init();

    function init() {
        // Load users on page load
        loadUsers();

        // Load pages and roles for the dropdowns
        loadPages();
        loadRoles();

        // Set up event listeners - Users
        addUserBtn.addEventListener('click', showAddUserModal);
        closeUserModalBtn.addEventListener('click', closeUserModal);
        cancelUserBtn.addEventListener('click', closeUserModal);
        userForm.addEventListener('submit', saveUser);
        closeDeleteUserModalBtn.addEventListener('click', closeDeleteUserModal);
        cancelDeleteUserBtn.addEventListener('click', closeDeleteUserModal);
        confirmDeleteUserBtn.addEventListener('click', deleteUser);

        // Set up event listeners - User Details
        closeUserDetailsBtn.addEventListener('click', closeUserDetails);
        addUserDetailBtn.addEventListener('click', showAddUserDetailModal);
        closeUserDetailModalBtn.addEventListener('click', closeUserDetailModal);
        cancelUserDetailBtn.addEventListener('click', closeUserDetailModal);
        userDetailForm.addEventListener('submit', saveUserDetail);
        closeDeleteUserDetailModalBtn.addEventListener('click', closeDeleteUserDetailModal);
        cancelDeleteUserDetailBtn.addEventListener('click', closeDeleteUserDetailModal);
        confirmDeleteUserDetailBtn.addEventListener('click', deleteUserDetail);

        // Set up event listener for detail type change
        detailTypeSelect.addEventListener('change', updateDetailIdDropdown);
    }

    /**
     * Loads all users from the API and displays them in the table
     */
    function loadUsers() {
        fetch('/addi/v1/auth/users')
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch users');
                }
                return response.json();
            })
            .then(data => {
                displayUsers(data);
            })
            .catch(error => {
                console.error('Error loading users:', error);
                usersTableBody.innerHTML = `
                    <tr>
                        <td colspan="5" class="px-6 py-4 text-center text-red-500">
                            Error loading users. Please try again.
                        </td>
                    </tr>
                `;
            });
    }

    /**
     * Loads all pages from the API for the dropdown
     */
    function loadPages() {
        fetch('/addi/v1/auth/pages')
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch pages');
                }
                return response.json();
            })
            .then(data => {
                pages = data;
            })
            .catch(error => {
                console.error('Error loading pages:', error);
            });
    }

    /**
     * Loads all roles from the API for the dropdown
     */
    function loadRoles() {
        fetch('/addi/v1/auth/roles')
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch roles');
                }
                return response.json();
            })
            .then(data => {
                roles = data;
            })
            .catch(error => {
                console.error('Error loading roles:', error);
            });
    }

    /**
     * Updates the detail ID dropdown based on the selected detail type
     */
    function updateDetailIdDropdown() {
        // Clear existing options except the first one
        while (detailIdSelect.options.length > 1) {
            detailIdSelect.remove(1);
        }

        const detailType = detailTypeSelect.value;

        if (detailType === 'page') {
            // Add pages to dropdown
            pages.forEach(page => {
                const option = document.createElement('option');
                option.value = page.id;
                option.textContent = page.page_name;
                detailIdSelect.appendChild(option);
            });
        } else if (detailType === 'role') {
            // Add roles to dropdown
            roles.forEach(role => {
                const option = document.createElement('option');
                option.value = role.id;
                option.textContent = role.role_name;
                detailIdSelect.appendChild(option);
            });
        }
    }

    /**
     * Displays the users in the table
     * @param {Array} users - The array of users to display
     */
    function displayUsers(users) {
        if (users.length === 0) {
            usersTableBody.innerHTML = `
                <tr>
                    <td colspan="5" class="px-6 py-4 text-center text-gray-500">
                        No users found. Click "Add New User" to create one.
                    </td>
                </tr>
            `;
            return;
        }

        usersTableBody.innerHTML = '';

        users.forEach(user => {
            const row = document.createElement('tr');
            row.className = 'hover:bg-gray-50';

            const createdAt = new Date(user.created_at).toLocaleString();
            const updatedAt = new Date(user.updated_at).toLocaleString();

            row.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">${escapeHtml(user.username)}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${escapeHtml(user.email_address || '')}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${user.permissions}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${createdAt}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${updatedAt}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <button class="text-primary-500 hover:text-primary-700 mr-3 details-btn" data-id="${user.id}" data-name="${escapeHtml(user.username)}">
                        Details
                    </button>
                    <button class="text-primary-500 hover:text-primary-700 mr-3 edit-user-btn" data-id="${user.id}">
                        Edit
                    </button>
                    <button class="text-red-500 hover:text-red-700 delete-user-btn" data-id="${user.id}">
                        Delete
                    </button>
                </td>
            `;

            usersTableBody.appendChild(row);
        });

        // Add event listeners to the buttons
        document.querySelectorAll('.edit-user-btn').forEach(button => {
            button.addEventListener('click', () => {
                const userId = button.getAttribute('data-id');
                editUser(userId);
            });
        });

        document.querySelectorAll('.delete-user-btn').forEach(button => {
            button.addEventListener('click', () => {
                const userId = button.getAttribute('data-id');
                showDeleteUserConfirmation(userId);
            });
        });

        document.querySelectorAll('.details-btn').forEach(button => {
            button.addEventListener('click', () => {
                const userId = button.getAttribute('data-id');
                const username = button.getAttribute('data-name');
                showUserDetails(userId, username);
            });
        });
    }

    /**
     * Shows the user details section and loads the details for the selected user
     * @param {string} userId - The ID of the user to show details for
     * @param {string} username - The username of the user
     */
    function showUserDetails(userId, username) {
        currentUserId = userId;
        userDetailsTitle.textContent = `Details for User: ${username}`;
        userDetailsSection.classList.remove('hidden');

        // Set the user ID for adding new details
        userDetailUserIdInput.value = userId;

        // Load user details
        loadUserDetails(userId);
    }

    /**
     * Loads the details for a specific user
     * @param {string} userId - The ID of the user to load details for
     */
    function loadUserDetails(userId) {
        // Use query parameter to filter by user_id
        fetch(`/addi/v1/auth/users_detail?user_id=${userId}`)
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch user details');
                }
                return response.json();
            })
            .then(data => {
                displayUserDetails(data);
            })
            .catch(error => {
                console.error('Error loading user details:', error);
                userDetailsTableBody.innerHTML = `
                    <tr>
                        <td colspan="5" class="px-6 py-4 text-center text-red-500">
                            Error loading user details. Please try again.
                        </td>
                    </tr>
                `;
            });
    }

    /**
     * Displays the user details in the table
     * @param {Array} userDetails - The array of user details to display
     */
    function displayUserDetails(userDetails) {
        if (userDetails.length === 0) {
            userDetailsTableBody.innerHTML = `
                <tr>
                    <td colspan="5" class="px-6 py-4 text-center text-gray-500">
                        No details found for this user. Click "Add Detail" to create one.
                    </td>
                </tr>
            `;
            return;
        }

        userDetailsTableBody.innerHTML = '';

        userDetails.forEach(detail => {
            const row = document.createElement('tr');
            row.className = 'hover:bg-gray-50';

            // Find the detail name based on the detail type
            let detailName = 'Unknown';
            if (detail.detail_type === 'page') {
                const page = pages.find(p => p.id === detail.detail_id);
                detailName = page ? page.page_name : 'Unknown Page';
            } else if (detail.detail_type === 'role') {
                const role = roles.find(r => r.id === detail.detail_id);
                detailName = role ? role.role_name : 'Unknown Role';
            }

            row.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">${escapeHtml(detail.detail_type)}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${escapeHtml(detailName)}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${escapeHtml(detail.action)}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${detail.permission}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <button class="text-primary-500 hover:text-primary-700 mr-3 edit-user-detail-btn" data-id="${detail.id}">
                        Edit
                    </button>
                    <button class="text-red-500 hover:text-red-700 delete-user-detail-btn" data-id="${detail.id}">
                        Delete
                    </button>
                </td>
            `;

            userDetailsTableBody.appendChild(row);
        });

        // Add event listeners to the buttons
        document.querySelectorAll('.edit-user-detail-btn').forEach(button => {
            button.addEventListener('click', () => {
                const detailId = button.getAttribute('data-id');
                editUserDetail(detailId);
            });
        });

        document.querySelectorAll('.delete-user-detail-btn').forEach(button => {
            button.addEventListener('click', () => {
                const detailId = button.getAttribute('data-id');
                showDeleteUserDetailConfirmation(detailId);
            });
        });
    }

    /**
     * Closes the user details section
     */
    function closeUserDetails() {
        userDetailsSection.classList.add('hidden');
        currentUserId = null;
    }

    /**
     * Shows the modal for adding a new user
     */
    function showAddUserModal() {
        userModalTitle.textContent = 'Add New User';
        userIdInput.value = '';
        usernameInput.value = '';
        emailAddressInput.value = '';
        passwordInput.value = '';
        permissionsInput.value = '';
        currentUserId = null;

        userModal.classList.remove('hidden');
    }

    /**
     * Shows the modal for editing an existing user
     * @param {string} userId - The ID of the user to edit
     */
    function editUser(userId) {
        fetch(`/addi/v1/auth/users/${userId}`)
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch user details');
                }
                return response.json();
            })
            .then(user => {
                userModalTitle.textContent = 'Edit User';
                userIdInput.value = user.id;
                usernameInput.value = user.username;
                emailAddressInput.value = user.email_address || '';
                passwordInput.value = ''; // Don't show the password
                permissionsInput.value = user.permissions;
                currentUserId = user.id;

                userModal.classList.remove('hidden');
            })
            .catch(error => {
                console.error('Error fetching user details:', error);
                alert('Failed to load user details. Please try again.');
            });
    }

    /**
     * Closes the user modal
     */
    function closeUserModal() {
        userModal.classList.add('hidden');
    }

    /**
     * Saves the user (create or update)
     * @param {Event} event - The form submit event
     */
    function saveUser(event) {
        event.preventDefault();

        const userData = {
            username: usernameInput.value,
            email_address: emailAddressInput.value,
            permissions: parseInt(permissionsInput.value)
        };

        // Only include password if it's not empty (for updates)
        if (passwordInput.value) {
            userData.password = passwordInput.value;
        }

        const url = currentUserId 
            ? `/addi/v1/auth/users/${currentUserId}` 
            : '/addi/v1/auth/users';

        const method = currentUserId ? 'PUT' : 'POST';

        fetch(url, {
            method: method,
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(userData)
        })
            .then(response => {
                if (!response.ok) {
                    return response.json().then(err => {
                        throw new Error(err.message || 'Failed to save user');
                    });
                }
                return response.json();
            })
            .then(() => {
                closeUserModal();
                loadUsers();
            })
            .catch(error => {
                console.error('Error saving user:', error);
                alert(error.message || 'Failed to save user. Please try again.');
            });
    }

    /**
     * Shows the delete confirmation modal for a user
     * @param {string} userId - The ID of the user to delete
     */
    function showDeleteUserConfirmation(userId) {
        currentUserId = userId;
        deleteUserModal.classList.remove('hidden');
    }

    /**
     * Closes the delete user confirmation modal
     */
    function closeDeleteUserModal() {
        deleteUserModal.classList.add('hidden');
    }

    /**
     * Deletes the current user
     */
    function deleteUser() {
        if (!currentUserId) {
            closeDeleteUserModal();
            return;
        }

        fetch(`/addi/v1/auth/users/${currentUserId}`, {
            method: 'DELETE'
        })
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to delete user');
                }
                closeDeleteUserModal();
                loadUsers();
                // If the user details section is open for this user, close it
                if (userDetailsSection.classList.contains('hidden') === false) {
                    closeUserDetails();
                }
            })
            .catch(error => {
                console.error('Error deleting user:', error);
                alert('Failed to delete user. Please try again.');
                closeDeleteUserModal();
            });
    }

    /**
     * Shows the modal for adding a new user detail
     */
    function showAddUserDetailModal() {
        userDetailModalTitle.textContent = 'Add New User Detail';
        userDetailIdInput.value = '';
        detailTypeSelect.value = '';
        detailIdSelect.value = '';
        actionSelect.value = '';
        permissionInput.value = '';
        currentUserDetailId = null;

        // Clear detail ID dropdown
        while (detailIdSelect.options.length > 1) {
            detailIdSelect.remove(1);
        }

        userDetailModal.classList.remove('hidden');
    }

    /**
     * Shows the modal for editing an existing user detail
     * @param {string} detailId - The ID of the user detail to edit
     */
    function editUserDetail(detailId) {
        fetch(`/addi/v1/auth/users_detail/${detailId}`)
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch user detail');
                }
                return response.json();
            })
            .then(detail => {
                userDetailModalTitle.textContent = 'Edit User Detail';
                userDetailIdInput.value = detail.id;
                userDetailUserIdInput.value = detail.user_id;
                detailTypeSelect.value = detail.detail_type;

                // Update detail ID dropdown based on detail type
                updateDetailIdDropdown();

                detailIdSelect.value = detail.detail_id;
                actionSelect.value = detail.action;
                permissionInput.value = detail.permission;
                currentUserDetailId = detail.id;

                userDetailModal.classList.remove('hidden');
            })
            .catch(error => {
                console.error('Error fetching user detail:', error);
                alert('Failed to load user detail. Please try again.');
            });
    }

    /**
     * Closes the user detail modal
     */
    function closeUserDetailModal() {
        userDetailModal.classList.add('hidden');
    }

    /**
     * Saves the user detail (create or update)
     * @param {Event} event - The form submit event
     */
    function saveUserDetail(event) {
        event.preventDefault();

        const userDetailData = {
            user_id: userDetailUserIdInput.value,
            detail_type: detailTypeSelect.value,
            detail_id: detailIdSelect.value,
            action: actionSelect.value,
            permission: parseInt(permissionInput.value)
        };

        const url = currentUserDetailId 
            ? `/addi/v1/auth/users_detail/${currentUserDetailId}`
            : '/addi/v1/auth/users_detail';

        const method = currentUserDetailId ? 'PUT' : 'POST';

        fetch(url, {
            method: method,
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(userDetailData)
        })
            .then(response => {
                if (!response.ok) {
                    return response.json().then(err => {
                        throw new Error(err.message || 'Failed to save user detail');
                    });
                }
                return response.json();
            })
            .then(() => {
                closeUserDetailModal();
                loadUserDetails(currentUserId);
            })
            .catch(error => {
                console.error('Error saving user detail:', error);
                alert(error.message || 'Failed to save user detail. Please try again.');
            });
    }

    /**
     * Shows the delete confirmation modal for a user detail
     * @param {string} detailId - The ID of the user detail to delete
     */
    function showDeleteUserDetailConfirmation(detailId) {
        currentUserDetailId = detailId;
        deleteUserDetailModal.classList.remove('hidden');
    }

    /**
     * Closes the delete user detail confirmation modal
     */
    function closeDeleteUserDetailModal() {
        deleteUserDetailModal.classList.add('hidden');
    }

    /**
     * Deletes the current user detail
     */
    function deleteUserDetail() {
        if (!currentUserDetailId) {
            closeDeleteUserDetailModal();
            return;
        }

        fetch(`/addi/v1/auth/users_detail/${currentUserDetailId}`, {
            method: 'DELETE'
        })
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to delete user detail');
                }
                closeDeleteUserDetailModal();
                loadUserDetails(currentUserId);
            })
            .catch(error => {
                console.error('Error deleting user detail:', error);
                alert('Failed to delete user detail. Please try again.');
                closeDeleteUserDetailModal();
            });
    }

    /**
     * Escapes HTML to prevent XSS attacks
     * @param {string} unsafe - The unsafe string to escape
     * @returns {string} - The escaped string
     */
    function escapeHtml(unsafe) {
        if (!unsafe) return '';
        return unsafe
            .replace(/&/g, "&amp;")
            .replace(/</g, "&lt;")
            .replace(/>/g, "&gt;")
            .replace(/"/g, "&quot;")
            .replace(/'/g, "&#039;");
    }
});
