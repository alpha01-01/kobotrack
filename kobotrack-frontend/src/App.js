import React, { useState, useEffect, useRef, createContext, useContext, useCallback } from 'react';
import { LogIn, LogOut, User, AlertCircle, CheckCircle, X, Eye, EyeOff, Users, Search, Plus, DollarSign, TrendingUp, FileText, Upload, RotateCcw, Zap, Download, School } from 'lucide-react';

const API_URL = (() => {
  if (process.env.REACT_APP_API_URL) return process.env.REACT_APP_API_URL;
  const host = (window.location.hostname || '').toLowerCase();
  if (host === 'localhost' || host === '127.0.0.1') return 'http://localhost:8080/api';
  return `${window.location.protocol}//${window.location.host}/api`;
})();

// ============================================================================
// ORG LABELS (school vs business: Students/Customers, Charges/Invoices, etc.)
// ============================================================================
function getOrgLabels(orgType) {
  const isBusiness = orgType === 'business';
  return {
    account: isBusiness ? 'Customers' : 'Students',
    accountSingular: isBusiness ? 'Customer' : 'Student',
    obligation: isBusiness ? 'Invoices' : 'Charges',
    obligationSingular: isBusiness ? 'Invoice' : 'Charge',
    payer: isBusiness ? 'Payers' : 'Parents',
    addAccount: isBusiness ? 'Add Customer' : 'Add Student',
    newAccount: isBusiness ? 'New Customer' : 'New Student',
    addObligation: isBusiness ? 'Add Invoice' : 'Add Charge',
    newObligation: isBusiness ? 'New Invoice' : 'New Charge',
    uploadAccounts: isBusiness ? 'Upload Customers CSV' : 'Upload Students CSV',
    uploadObligations: isBusiness ? 'Upload Invoices CSV' : 'Upload Charges CSV',
    bulkAccounts: isBusiness ? 'Bulk Customers' : 'Bulk Students',
    bulkObligations: isBusiness ? 'Bulk Invoices' : 'Bulk Charges',
    totalObligations: isBusiness ? 'Total Invoices' : 'Total Charges',
    searchPlaceholder: isBusiness ? 'Search customers...' : 'Search students...',
    contactPhoneLabel: isBusiness ? 'Contact phone' : 'Parent phone',
    contactPhonePlaceholder: isBusiness ? 'Contact phone' : 'Parent phone',
    classLabel: isBusiness ? 'Department' : 'Class',
    classPlaceholder: isBusiness ? 'Department (optional)' : 'Class',
    termLabel: isBusiness ? 'Period / Reference' : 'Term',
    termPlaceholder: isBusiness ? 'e.g. 2025-Q1 or Invoice ref' : 'e.g. 2025-T1',
    reportClassLabel: isBusiness ? 'Department' : 'Class',
    reportTermLabel: isBusiness ? 'Period' : 'Term',
    reportGroupByClass: isBusiness ? 'Department' : 'Class',
    reportGroupByTerm: isBusiness ? 'Period' : 'Term',
    allClassesOption: isBusiness ? 'All Departments' : 'All Classes',
    allTermsOption: isBusiness ? 'All Periods' : 'All Terms',
    bulkFormatContact: isBusiness ? 'ContactPhone' : 'ParentPhone',
    bulkFormatGroup: isBusiness ? 'Department' : 'ClassName',
    bulkFormatPeriod: isBusiness ? 'Period' : 'Term',
    obligationIdLabel: isBusiness ? 'Invoice Number' : 'Charge ID',
    dueDateLabel: isBusiness ? 'Due Date' : 'Due Date',
  };
}

function normalizeHexColor(value, fallback) {
  if (!value || typeof value !== 'string') return fallback;
  const trimmed = value.trim();
  if (!/^#[0-9A-Fa-f]{6}$/.test(trimmed)) return fallback;
  return trimmed.toUpperCase();
}

function getBrandTheme(user) {
  const primary = normalizeHexColor(user?.primary_color, '#16A34A');
  const secondary = normalizeHexColor(user?.secondary_color, '#15803D');
  return {
    primary,
    secondary,
    logoUrl: (user?.logo_url || '').trim(),
    schoolName: user?.school_name || 'KoboTrack'
  };
}

function detectTenantFromHost() {
  const rawHost = (window.location.hostname || '').trim().toLowerCase();
  if (!rawHost || rawHost === 'localhost' || rawHost === '127.0.0.1') return '';
  const parts = rawHost.split('.');
  const reserved = new Set(['', 'www', 'app', 'api', 'portal', 'staff']);
  let candidates = [];
  if (parts[parts.length - 1] === 'localhost') {
    candidates = parts.slice(0, -1);
  } else {
    if (parts.length < 3) return '';
    candidates = parts.slice(0, -2);
  }
  for (let i = candidates.length - 1; i >= 0; i -= 1) {
    const c = (candidates[i] || '').trim();
    if (!reserved.has(c)) return c;
  }
  return '';
}

function detectHostSurface() {
  const rawHost = (window.location.hostname || '').trim().toLowerCase();
  if (!rawHost || rawHost === 'localhost' || rawHost === '127.0.0.1') return '';
  const parts = rawHost.split('.');
  let candidates = [];
  if (parts[parts.length - 1] === 'localhost') {
    candidates = parts.slice(0, -1);
  } else if (parts.length >= 3) {
    candidates = parts.slice(0, -2);
  }
  if (candidates.includes('portal')) return 'portal';
  if (candidates.includes('staff')) return 'staff';
  return '';
}

function buildSurfaceUrl(targetSurface) {
  const surface = (targetSurface || '').trim().toLowerCase();
  if (surface !== 'staff' && surface !== 'portal') return '';

  const protocol = window.location.protocol;
  const rawHost = (window.location.hostname || '').trim().toLowerCase();
  const rawPort = (window.location.port || '').trim();
  const reserved = new Set(['', 'www', 'app', 'api', 'portal', 'staff']);
  const tenant = detectTenantFromHost();

  if (!rawHost || rawHost === 'localhost' || rawHost === '127.0.0.1') {
    return `${window.location.origin}/${surface}`;
  }

  const parts = rawHost.split('.');
  let subdomains = [];
  let root = [];

  if (parts[parts.length - 1] === 'localhost') {
    root = ['localhost'];
    subdomains = parts.slice(0, -1);
  } else if (parts.length >= 3) {
    root = parts.slice(-2);
    subdomains = parts.slice(0, -2);
  } else {
    return '';
  }

  const nonSurface = subdomains.filter((p) => p && p !== 'portal' && p !== 'staff');
  const rebuiltSubdomains = [];
  rebuiltSubdomains.push(surface);
  for (const label of nonSurface) {
    if (!reserved.has(label)) rebuiltSubdomains.push(label);
  }

  if (rebuiltSubdomains.length === 1 && tenant) {
    rebuiltSubdomains.push(tenant);
  }
  if (rebuiltSubdomains.length === 1) return '';

  const targetHost = [...rebuiltSubdomains, ...root].join('.');
  const portPart = rawPort ? `:${rawPort}` : '';
  return `${protocol}//${targetHost}${portPart}/${surface}`;
}

function navigateToSurface(targetSurface) {
  const url = buildSurfaceUrl(targetSurface);
  if (!url) {
    window.history.replaceState({}, '', `/${targetSurface}`);
    return false;
  }
  window.location.assign(url);
  return true;
}

// ============================================================================
// AUTH CONTEXT
// ============================================================================
const AuthContext = createContext(null);

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) throw new Error('useAuth must be used within AuthProvider');
  return context;
};

const ParentAuthContext = createContext(null);

export const useParentAuth = () => {
  const context = useContext(ParentAuthContext);
  if (!context) throw new Error('useParentAuth must be used within ParentAuthProvider');
  return context;
};

function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [token, setToken] = useState(localStorage.getItem('token'));
  const [loading, setLoading] = useState(true);

  // Session inactivity tracking (client-side warning + heartbeat)
  const INACTIVITY_MS = 30 * 60 * 1000; // 30 minutes
  const WARNING_MS = 2 * 60 * 1000; // show warning 2 minutes before logout
  const inactivityTimerRef = useRef(null);
  const countdownIntervalRef = useRef(null);
  const [showTimeoutWarning, setShowTimeoutWarning] = useState(false);
  const [countdownSec, setCountdownSec] = useState(0);

  const logout = useCallback(async () => {
    if (token) {
      try {
        await fetch(`${API_URL}/auth/logout`, {
          method: 'POST',
          headers: { 'Authorization': `Bearer ${token}` }
        });
      } catch (err) {
        console.error('Logout failed:', err);
      }
    }
    setToken(null);
    setUser(null);
    localStorage.removeItem('token');
  }, [token]);

  const resetInactivityTimer = useCallback(() => {
    if (!token) return;
    setShowTimeoutWarning(false);
    if (countdownIntervalRef.current) {
      clearInterval(countdownIntervalRef.current);
      countdownIntervalRef.current = null;
    }
    if (inactivityTimerRef.current) {
      clearTimeout(inactivityTimerRef.current);
      inactivityTimerRef.current = null;
    }

    inactivityTimerRef.current = setTimeout(() => {
      setShowTimeoutWarning(true);
      let remaining = Math.floor(WARNING_MS / 1000);
      setCountdownSec(remaining);
      countdownIntervalRef.current = setInterval(() => {
        remaining -= 1;
        setCountdownSec(remaining);
        if (remaining <= 0) {
          clearInterval(countdownIntervalRef.current);
          countdownIntervalRef.current = null;
          logout();
        }
      }, 1000);
    }, INACTIVITY_MS - WARNING_MS);
  }, [token, logout]);

  const fetchCurrentUser = useCallback(async () => {
    if (!token) {
      setLoading(false);
      return;
    }
    
    try {
      const res = await fetch(`${API_URL}/auth/me`, {
        headers: { 'Authorization': `Bearer ${token}` }
      });
      if (res.ok) {
        const userData = await res.json();
        setUser(userData);
      } else {
        logout();
      }
    } catch (err) {
      console.error('Failed to fetch user:', err);
      logout();
    } finally {
      setLoading(false);
    }
  }, [token, logout]);

  useEffect(() => {
    fetchCurrentUser();
  }, [fetchCurrentUser]);

  // activity listeners to reset inactivity timer
  useEffect(() => {
    const events = ['mousemove', 'keydown', 'click', 'touchstart'];
    const handleActivity = () => resetInactivityTimer();

    if (token) {
      events.forEach((e) => window.addEventListener(e, handleActivity));
      resetInactivityTimer();
    }

    return () => {
      events.forEach((e) => window.removeEventListener(e, handleActivity));
      if (inactivityTimerRef.current) {
        clearTimeout(inactivityTimerRef.current);
        inactivityTimerRef.current = null;
      }
      if (countdownIntervalRef.current) {
        clearInterval(countdownIntervalRef.current);
        countdownIntervalRef.current = null;
      }
    };
  }, [token, resetInactivityTimer]);

  const staySignedIn = async () => {
    try {
      if (token) {
        await fetch(`${API_URL}/auth/me`, { headers: { Authorization: `Bearer ${token}` } });
      }
    } catch (err) {
      console.error('Heartbeat failed', err);
    } finally {
      resetInactivityTimer();
      setShowTimeoutWarning(false);
    }
  };

  const login = async (email, password) => {
    try {
      const payload = JSON.stringify({ 
        email: email.trim(), 
        password: password
      });

      const res = await fetch(`${API_URL.replace('/api', '')}/api/auth/login`, {
        method: 'POST',
        headers: { 
          'Content-Type': 'application/json; charset=UTF-8'
        },
        body: payload
      });

      if (!res.ok) {
        const error = await res.json().catch(() => ({ error: 'Login failed' }));
        throw new Error(error.error || 'Login failed');
      }

      const data = await res.json();
      setToken(data.token);
      setUser(data.user);
      localStorage.setItem('token', data.token);
      return data;
    } catch (err) {
      if (err.message === 'Failed to fetch') {
        throw new Error('Cannot connect to server. Is the backend running?');
      }
      throw err;
    }
  };

  const value = {
    user,
    token,
    login,
    logout,
    isAuthenticated: !!token && !!user,
    isPlatformAdmin: user?.role === 'system_admin',
    isAdmin: user?.role === 'admin' || user?.role === 'system_admin',
    isAccountant: user?.role === 'accountant' || user?.role === 'admin' || user?.role === 'system_admin',
    loading
  };

  return (
    <AuthContext.Provider value={value}>
      {children}
      {showTimeoutWarning && user && (
        <div className="fixed inset-0 flex items-end justify-center p-4 pointer-events-none">
          <div className="max-w-md w-full bg-white border rounded-lg p-4 shadow-lg pointer-events-auto">
            <div className="flex items-center justify-between">
              <div>
                <p className="font-medium">Session expiring soon</p>
                <p className="text-sm text-gray-600">You will be logged out in {countdownSec} seconds due to inactivity.</p>
              </div>
              <div className="flex items-center space-x-2">
                <button onClick={staySignedIn} className="bg-green-600 text-white px-3 py-1 rounded">Stay signed in</button>
                <button onClick={logout} className="bg-gray-200 px-3 py-1 rounded">Logout now</button>
              </div>
            </div>
          </div>
        </div>
      )}
    </AuthContext.Provider>
  );
}

function ParentAuthProvider({ children }) {
  const [parentToken, setParentToken] = useState(localStorage.getItem('parent_token'));
  const [parentStudent, setParentStudent] = useState(null);
  const [parentStudents, setParentStudents] = useState([]);
  const [portalContext, setPortalContext] = useState(() => {
    const raw = localStorage.getItem('portal_context');
    if (!raw) return null;
    try { return JSON.parse(raw); } catch (_) { return null; }
  });
  const [loading, setLoading] = useState(false);

  const logout = useCallback(async () => {
    if (parentToken) {
      try {
        await fetch(`${API_URL}/portal/logout`, {
          method: 'POST',
          headers: { 'Authorization': `Bearer ${parentToken}` }
        });
      } catch (err) {
        console.error('Parent logout failed:', err);
      }
    }
    setParentToken(null);
    setParentStudent(null);
    setPortalContext(null);
    localStorage.removeItem('parent_token');
    localStorage.removeItem('portal_context');
  }, [parentToken]);

  const fetchParent = useCallback(async () => {
    if (!parentToken) {
      return;
    }
    setLoading(true);
    try {
      const res = await fetch(`${API_URL}/portal/me`, {
        headers: { 'Authorization': `Bearer ${parentToken}` }
      });
      if (res.ok) {
        const data = await res.json();
        setParentStudent(data.student);
        setParentStudents(data.students || []);
      } else {
        logout();
      }
    } catch (err) {
      console.error('Failed to fetch parent:', err);
      logout();
    } finally {
      setLoading(false);
    }
  }, [parentToken, logout]);

  useEffect(() => {
    fetchParent();
  }, [fetchParent]);

  const login = async (organizationCode, parentPhone, accountCode) => {
    const res = await fetch(`${API_URL}/portal/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=UTF-8' },
      body: JSON.stringify({
        organization_code: organizationCode.trim(),
        parent_phone: parentPhone.trim(),
        account_code: (accountCode || '').trim(),
        student_id: (accountCode || '').trim()
      })
    });
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Login failed' }));
      throw new Error(error.error || 'Login failed');
    }
    const data = await res.json();
    setParentToken(data.token);
    setParentStudent(data.student);
    setParentStudents(data.students || []);
    const ctx = {
      organization_code: data.organization_code || organizationCode.trim(),
      organization_name: data.organization_name || '',
      organization_type: data.organization_type || 'school',
      portal_title: (data.organization_type === 'business' ? 'Customer Portal' : 'Parent Portal')
    };
    setPortalContext(ctx);
    localStorage.setItem('parent_token', data.token);
    localStorage.setItem('portal_context', JSON.stringify(ctx));
    return data;
  };

  const value = {
    parentStudent,
    parentStudents,
    portalContext,
    parentToken,
    login,
    logout,
    isParentAuthenticated: !!parentToken && !!parentStudent,
    loading
  };

  return (
    <ParentAuthContext.Provider value={value}>
      {children}
    </ParentAuthContext.Provider>
  );
}

// ============================================================================
// API CLIENT
// ============================================================================
class ApiClient {
  constructor(getToken) {
    this.getToken = getToken;
  }

  async request(endpoint, options = {}) {
    const token = this.getToken();
    const headers = {
      'Content-Type': 'application/json',
      ...options.headers
    };

    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const res = await fetch(`${API_URL}${endpoint}`, { ...options, headers });

    if (res.status === 401) {
      localStorage.removeItem('token');
      window.location.reload();
      throw new Error('Session expired');
    }

    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Request failed' }));
      throw new Error(error.error || `Request failed`);
    }

    return res.json();
  }

  async upload(endpoint, formData) {
    const token = this.getToken();
    const headers = {};
    if (token) headers['Authorization'] = `Bearer ${token}`;

    const res = await fetch(`${API_URL}${endpoint}`, {
      method: 'POST',
      headers,
      body: formData
    });

    if (res.status === 401) {
      localStorage.removeItem('token');
      window.location.reload();
      throw new Error('Session expired');
    }

    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Upload failed' }));
      throw new Error(error.error || 'Upload failed');
    }

    return res.json();
  }
}

class ParentApiClient {
  constructor(getToken, onUnauthorized) {
    this.getToken = getToken;
    this.onUnauthorized = onUnauthorized;
  }

  async request(endpoint, options = {}) {
    const token = this.getToken();
    const headers = {
      'Content-Type': 'application/json',
      ...options.headers
    };

    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const res = await fetch(`${API_URL}${endpoint}`, { ...options, headers });

    if (res.status === 401) {
      if (this.onUnauthorized) this.onUnauthorized();
      throw new Error('Session expired');
    }

    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Request failed' }));
      throw new Error(error.error || `Request failed`);
    }

    return res.json();
  }
}

// ============================================================================
// TOASTS + SHARED UI
// ============================================================================
function Toast({ message, type, onClose }) {
  const bgColor = type === 'success' ? 'bg-green-100 border-green-400 text-green-700'
    : type === 'error' ? 'bg-red-100 border-red-400 text-red-700'
    : type === 'warning' ? 'bg-yellow-100 border-yellow-400 text-yellow-800'
    : 'bg-blue-100 border-blue-400 text-blue-700';

  const Icon = type === 'success' ? CheckCircle : AlertCircle;

  return (
    <div className={`border px-4 py-3 rounded flex items-center justify-between shadow ${bgColor}`}>
      <div className="flex items-center">
        <Icon className="w-5 h-5 mr-2" />
        <span className="text-sm">{message}</span>
      </div>
      <button onClick={onClose}><X className="w-4 h-4" /></button>
    </div>
  );
}

function ToastContainer({ toasts, onClose }) {
  return (
    <div className="fixed top-4 right-4 z-50 space-y-2 w-full max-w-sm">
      {toasts.map((t) => (
        <Toast
          key={t.id}
          message={t.message}
          type={t.type}
          onClose={() => onClose(t.id)}
        />
      ))}
    </div>
  );
}

function LoadingState({ label = 'Loading...' }) {
  return (
    <div className="text-center py-8">
      <div className="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-green-600"></div>
      <p className="mt-3 text-sm text-gray-600">{label}</p>
    </div>
  );
}

function ConfirmDialog({
  open,
  title,
  message,
  confirmLabel = 'Confirm',
  cancelLabel = 'Cancel',
  onConfirm,
  onCancel
}) {
  if (!open) return null;
  return (
    <div className="fixed inset-0 bg-black/40 flex items-center justify-center z-50 p-4">
      <div className="bg-white rounded-lg shadow-xl max-w-md w-full p-6">
        <h3 className="text-lg font-semibold text-gray-800">{title}</h3>
        <p className="text-sm text-gray-600 mt-2">{message}</p>
        <div className="mt-6 flex justify-end space-x-2">
          <button onClick={onCancel} className="bg-gray-200 px-4 py-2 rounded">
            {cancelLabel}
          </button>
          <button onClick={onConfirm} className="bg-red-600 text-white px-4 py-2 rounded">
            {confirmLabel}
          </button>
        </div>
      </div>
    </div>
  );
}

function Pagination({ totalItems, pageSize, currentPage, onPageChange, onPageSizeChange }) {
  const totalPages = Math.max(1, Math.ceil(totalItems / pageSize));
  const safePage = Math.min(currentPage, totalPages);
  const start = totalItems === 0 ? 0 : (safePage - 1) * pageSize + 1;
  const end = Math.min(safePage * pageSize, totalItems);

  return (
    <div className="flex items-center justify-between pt-4">
      <div className="text-sm text-gray-600">
        Showing {start}-{end} of {totalItems}
      </div>
      <div className="flex items-center space-x-2">
        <select
          value={pageSize}
          onChange={(e) => onPageSizeChange(parseInt(e.target.value, 10))}
          className="border rounded px-2 py-1 text-sm"
        >
          {[10, 25, 50].map((size) => (
            <option key={size} value={size}>{size}/page</option>
          ))}
        </select>
        <button
          onClick={() => onPageChange(Math.max(1, safePage - 1))}
          disabled={safePage <= 1}
          className="px-3 py-1 border rounded text-sm disabled:opacity-50"
        >
          Prev
        </button>
        <span className="text-sm">{safePage} / {totalPages}</span>
        <button
          onClick={() => onPageChange(Math.min(totalPages, safePage + 1))}
          disabled={safePage >= totalPages}
          className="px-3 py-1 border rounded text-sm disabled:opacity-50"
        >
          Next
        </button>
      </div>
    </div>
  );
}

// ============================================================================
// LOGIN PAGE
// ============================================================================
function getPasswordStrength(password) {
  let score = 0;
  if (password.length >= 12) score++;
  if (/[A-Z]/.test(password)) score++;
  if (/[a-z]/.test(password)) score++;
  if (/[0-9]/.test(password)) score++;
  if (/[^A-Za-z0-9]/.test(password)) score++;
  if (score <= 2) return { label: 'Weak', color: 'text-red-600' };
  if (score === 3 || score === 4) return { label: 'Medium', color: 'text-yellow-600' };
  if (score === 5) return { label: 'Strong', color: 'text-green-600' };
  return { label: '', color: '' };
}

function StaffLoginPage({ onSwitchToPortal, hostSurface }) {
  const { login } = useAuth();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      await login(email, password);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const strength = getPasswordStrength(password);

  return (
    <div className="min-h-screen bg-gradient-to-br from-green-50 to-green-100 flex items-center justify-center p-4">
      <div className="bg-white rounded-lg shadow-xl p-8 w-full max-w-md">
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-16 h-16 bg-green-600 rounded-full mb-4">
            <LogIn className="w-8 h-8 text-white" />
          </div>
          <h1 className="text-3xl font-bold text-gray-800">KoboTrack</h1>
          <p className="text-gray-600 mt-2">Financial Reconciliation System</p>
          <div className="mt-4 flex items-center justify-center space-x-2 text-xs">
            <button
              type="button"
              className="bg-green-600 text-white px-3 py-1 rounded"
            >
              Staff Login
            </button>
            {hostSurface !== 'staff' && (
              <button
                type="button"
                onClick={onSwitchToPortal}
                className="bg-gray-200 px-3 py-1 rounded"
              >
                Portal Login
              </button>
            )}
          </div>
        </div>

        {error && (
          <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded flex items-start text-red-700 text-sm">
            <AlertCircle className="w-4 h-4 mr-2 flex-shrink-0 mt-0.5" />
            <div>
              <p className="font-medium">{error}</p>
              {error.includes('Cannot connect') && (
                <p className="mt-1 text-xs">
                  Make sure: <code className="bg-red-100 px-1 rounded">go run main.go</code>
                </p>
              )}
            </div>
          </div>
        )}

        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Email</label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && handleSubmit(e)}
              className="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-green-500"
              placeholder="admin@kobotrack.com"
              disabled={loading}
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Password</label>
            <div className="relative">
              <input
                type={showPassword ? "text" : "password"}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                onKeyPress={(e) => e.key === 'Enter' && handleSubmit(e)}
                className="w-full px-4 py-2 pr-10 border rounded-lg focus:ring-2 focus:ring-green-500"
                placeholder="••••••••"
                disabled={loading}
              />
              <button
                type="button"
                onClick={() => setShowPassword(!showPassword)}
                className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500"
              >
                {showPassword ? <EyeOff className="w-5 h-5" /> : <Eye className="w-5 h-5" />}
              </button>
            </div>
            {password && (
              <div className={`mt-1 text-xs font-medium ${strength.color}`}>{`Strength: ${strength.label}`}</div>
            )}
          </div>

          <button
            onClick={handleSubmit}
            disabled={loading || !email || !password}
            className="w-full bg-green-600 text-white py-3 rounded-lg font-medium hover:bg-green-700 disabled:bg-gray-400"
          >
            {loading ? 'Signing in...' : 'Sign In'}
          </button>
        </div>

        <div className="mt-6 p-4 bg-gray-50 rounded-lg text-xs">
          <p className="font-medium mb-2">Demo Credentials:</p>
          <p><strong>Admin:</strong> admin@kobotrack.com</p>
          <p className="text-orange-600 mt-2">⚠️ Change password after login</p>
        </div>
      </div>
    </div>
  );
}

function PortalLoginPage({ onSwitchToStaff, showNotification, hostSurface }) {
  const { login } = useParentAuth();
  const [organizationCode, setOrganizationCode] = useState(() => detectTenantFromHost());
  const [parentPhone, setParentPhone] = useState('');
  const [accountCode, setAccountCode] = useState('');
  const [portalInfo, setPortalInfo] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const hostTenantCode = React.useMemo(() => detectTenantFromHost(), []);
  const organizationLocked = !!hostTenantCode;

  useEffect(() => {
    const org = organizationCode.trim();
    if (!org) {
      setPortalInfo(null);
      return;
    }
    const t = setTimeout(async () => {
      try {
        const res = await fetch(`${API_URL}/portal/context?organization_code=${encodeURIComponent(org)}`);
        if (!res.ok) {
          setPortalInfo(null);
          return;
        }
        const data = await res.json();
        setPortalInfo(data);
      } catch (_) {
        setPortalInfo(null);
      }
    }, 250);
    return () => clearTimeout(t);
  }, [organizationCode]);

  const isBusinessPortal = portalInfo?.organization_type === 'business';
  const portalTitle = portalInfo?.portal_title || 'Portal Login';
  const subtitle = portalInfo?.organization_name
    ? `Access portal for ${portalInfo.organization_name}`
    : 'Access your organization portal';
  const contactLabel = portalInfo?.contact_label || 'Parent/Customer Phone';
  const accountLabel = portalInfo?.account_label || 'Student/Customer ID (optional)';

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    if (!organizationCode.trim()) {
      const msg = 'Organization code is required';
      setError(msg);
      if (showNotification) showNotification(msg, 'error');
      return;
    }
    setLoading(true);
    try {
      await login(organizationCode, parentPhone, accountCode);
    } catch (err) {
      setError(err.message || 'Login failed');
      if (showNotification) showNotification(err.message || 'Login failed', 'error');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-green-50 to-green-100 flex items-center justify-center p-4">
      <div className="bg-white rounded-lg shadow-xl p-8 w-full max-w-md">
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-16 h-16 bg-green-600 rounded-full mb-4">
            <User className="w-8 h-8 text-white" />
          </div>
          <h1 className="text-3xl font-bold text-gray-800">{portalTitle}</h1>
          <p className="text-gray-600 mt-2">{subtitle}</p>
          <div className="mt-4 flex items-center justify-center space-x-2 text-xs">
            {hostSurface !== 'portal' && (
              <button
                type="button"
                onClick={onSwitchToStaff}
                className="bg-gray-200 px-3 py-1 rounded"
              >
                Staff Login
              </button>
            )}
            {hostSurface === 'portal' ? (
              <span className="bg-green-100 text-green-700 px-3 py-1 rounded">Portal</span>
            ) : (
              <span className="bg-green-600 text-white px-3 py-1 rounded">Portal Login</span>
            )}
          </div>
        </div>

        {error && (
          <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded flex items-start text-red-700 text-sm">
            <AlertCircle className="w-4 h-4 mr-2 flex-shrink-0 mt-0.5" />
            <p className="font-medium">{error}</p>
          </div>
        )}

        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Organization Code</label>
            <input
              type="text"
              value={organizationCode}
              onChange={(e) => setOrganizationCode(e.target.value)}
              className="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-green-500"
              placeholder="e.g. SCHabc12345"
              disabled={loading || organizationLocked}
            />
            {organizationLocked && (
              <p className="text-xs text-gray-500 mt-1">Detected from your portal URL.</p>
            )}
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">{contactLabel}</label>
            <input
              type="tel"
              value={parentPhone}
              onChange={(e) => setParentPhone(e.target.value)}
              className="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-green-500"
              placeholder="0241234567"
              disabled={loading}
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              {accountLabel}
            </label>
            <input
              type="text"
              value={accountCode}
              onChange={(e) => setAccountCode(e.target.value)}
              className="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-green-500"
              placeholder={isBusinessPortal ? 'CUS12345' : 'STU12345'}
              disabled={loading}
            />
            <p className="text-xs text-gray-500 mt-1">
              {isBusinessPortal
                ? 'Leave blank if this phone is linked to multiple customers.'
                : 'Leave blank if this phone is linked to multiple students.'}
            </p>
          </div>

          <button
            onClick={handleSubmit}
            disabled={loading || !parentPhone}
            className="w-full bg-green-600 text-white py-3 rounded-lg font-medium hover:bg-green-700 disabled:bg-gray-400"
          >
            {loading ? 'Signing in...' : 'Sign In'}
          </button>
        </div>
      </div>
    </div>
  );
}

// ============================================================================
// APP HEADER
// ============================================================================
function AppHeader({ brandTheme }) {
  const { user, logout } = useAuth();
  const theme = brandTheme || getBrandTheme(user);

  return (
    <header className="text-white shadow-lg" style={{ backgroundColor: theme.primary }}>
      <div className="max-w-7xl mx-auto px-4 py-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            {theme.logoUrl && (
              <img
                src={theme.logoUrl}
                alt={`${theme.schoolName} logo`}
                className="w-12 h-12 rounded bg-white object-cover"
                onError={(e) => { e.currentTarget.style.display = 'none'; }}
              />
            )}
            <div>
              <h1 className="text-3xl font-bold">{theme.schoolName || 'KoboTrack'}</h1>
              <p className="text-sm" style={{ color: '#ECFDF3' }}>Financial Reconciliation</p>
            </div>
          </div>
          <div className="flex items-center space-x-4">
            <div className="text-right">
              <div className="flex items-center space-x-2">
                <User className="w-4 h-4" />
                <span className="font-medium">{user?.full_name}</span>
              </div>
              <p className="text-xs capitalize" style={{ color: '#DCFCE7' }}>{user?.role}</p>
            </div>
            <button
              onClick={logout}
              className="flex items-center space-x-2 px-4 py-2 rounded"
              style={{ backgroundColor: theme.secondary }}
            >
              <LogOut className="w-4 h-4" />
              <span>Logout</span>
            </button>
          </div>
        </div>
      </div>
    </header>
  );
}

// ============================================================================
// DASHBOARD VIEW
// ============================================================================
function DashboardView({ api, labels }) {
  const { user, isPlatformAdmin } = useAuth();
  const L = labels || getOrgLabels(user?.organization_type || 'school');
  const [dashboard, setDashboard] = React.useState(null);
  const [loading, setLoading] = React.useState(true);
  const [schools, setSchools] = React.useState([]);
  const [selectedSchool, setSelectedSchool] = React.useState('');

  React.useEffect(() => {
    loadDashboard();
  }, [selectedSchool, isPlatformAdmin]);

  React.useEffect(() => {
    if (!isPlatformAdmin) return;
    loadSchools();
  }, [isPlatformAdmin]);

  const loadSchools = async () => {
    try {
      const data = await api.request('/schools');
      setSchools(data || []);
    } catch (err) {
      console.error('Failed to load schools for dashboard filter:', err);
    }
  };

  const loadDashboard = async () => {
    setLoading(true);
    try {
      const query = isPlatformAdmin && selectedSchool ? `?school_id=${encodeURIComponent(selectedSchool)}` : '';
      const data = await api.request(`/dashboard${query}`);
      setDashboard(data);
    } catch (err) {
      console.error('Failed to load dashboard:', err);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return <LoadingState label="Loading dashboard..." />;
  }

  if (!dashboard) {
    return <div className="text-center py-8 text-red-600">Failed to load dashboard</div>;
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-3">
        <h2 className="text-2xl font-bold text-gray-800">Dashboard</h2>
        {isPlatformAdmin && (
          <div className="flex items-center gap-2">
            <label className="text-sm text-gray-600">Scope</label>
            <select
              value={selectedSchool}
              onChange={(e) => setSelectedSchool(e.target.value)}
              className="px-3 py-2 border rounded focus:ring-2 focus:ring-green-500 text-sm"
            >
              <option value="">All schools</option>
              {schools.map((s) => (
                <option key={s.id} value={String(s.id)}>
                  {s.name} ({s.school_id || s.id})
                </option>
              ))}
            </select>
          </div>
        )}
      </div>
      
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <StatCard
          icon={<DollarSign className="w-8 h-8 text-blue-600" />}
          label="Total Expected"
          value={`GH₵ ${(dashboard.total_expected || 0).toFixed(2)}`}
          bgColor="bg-blue-50"
        />
        <StatCard
          icon={<TrendingUp className="w-8 h-8 text-green-600" />}
          label="Total Collected"
          value={`GH₵ ${(dashboard.total_collected || 0).toFixed(2)}`}
          bgColor="bg-green-50"
        />
        <StatCard
          icon={<FileText className="w-8 h-8 text-yellow-600" />}
          label="Outstanding"
          value={`GH₵ ${(dashboard.outstanding || 0).toFixed(2)}`}
          bgColor="bg-yellow-50"
        />
        <StatCard
          icon={<Users className="w-8 h-8 text-purple-600" />}
          label="Collection Rate"
          value={`${(dashboard.collection_rate || 0).toFixed(1)}%`}
          bgColor="bg-purple-50"
        />
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-gray-600 text-sm font-medium mb-2">Unmatched Payments</h3>
          <p className="text-3xl font-bold text-red-600">{dashboard.unmatched_payments || 0}</p>
        </div>
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-gray-600 text-sm font-medium mb-2">{L.totalObligations}</h3>
          <p className="text-3xl font-bold text-gray-800">{dashboard.total_charges || 0}</p>
        </div>
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-gray-600 text-sm font-medium mb-2">Total Payments</h3>
          <p className="text-3xl font-bold text-gray-800">{dashboard.total_payments || 0}</p>
        </div>
      </div>
    </div>
  );
}

function StatCard({ icon, label, value, bgColor }) {
  return (
    <div className={`${bgColor} p-6 rounded-lg shadow`}>
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm font-medium text-gray-600">{label}</p>
          <p className="text-2xl font-bold text-gray-800 mt-1">{value}</p>
        </div>
        {icon}
      </div>
    </div>
  );
}

// ============================================================================
// STUDENTS VIEW
// ============================================================================
function StudentsView({ api, showNotification, labels }) {
  const { user, isAccountant } = useAuth();
  const L = labels || getOrgLabels(user?.organization_type || 'school');
  const [students, setStudents] = React.useState([]);
  const [loading, setLoading] = React.useState(true);
  const [showForm, setShowForm] = React.useState(false);
  const [searchTerm, setSearchTerm] = React.useState('');
  const [page, setPage] = React.useState(1);
  const [pageSize, setPageSize] = React.useState(10);
  const [form, setForm] = React.useState({
    first_name: '', 
    last_name: '', 
    parent_phone: '', 
    class_name: '', 
    phone_number: ''
  });
  const [submitting, setSubmitting] = React.useState(false);

  React.useEffect(() => {
    loadStudents();
  }, []);

  const loadStudents = async () => {
    try {
      const data = await api.request('/students');
      setStudents(data || []);
    } catch (err) {
      showNotification('Failed to load students: ' + err.message, 'error');
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async () => {
    setSubmitting(true);
    try {
      await api.request('/students', {
        method: 'POST',
        body: JSON.stringify(form)
      });
      showNotification(`${L.accountSingular} created successfully`);
      setShowForm(false);
      setForm({ first_name: '', last_name: '', parent_phone: '', class_name: '', phone_number: '' });
      loadStudents();
    } catch (err) {
      showNotification(err.message, 'error');
    } finally {
      setSubmitting(false);
    }
  };

  const filteredStudents = students.filter(s =>
    (s.first_name || '').toLowerCase().includes(searchTerm.toLowerCase()) ||
    (s.last_name || '').toLowerCase().includes(searchTerm.toLowerCase()) ||
    (s.class_name || '').toLowerCase().includes(searchTerm.toLowerCase())
  );

  React.useEffect(() => {
    setPage(1);
  }, [searchTerm, students.length]);

  const totalPages = Math.max(1, Math.ceil(filteredStudents.length / pageSize));

  React.useEffect(() => {
    if (page > totalPages) setPage(totalPages);
  }, [page, totalPages]);

  const pagedStudents = filteredStudents.slice(
    (page - 1) * pageSize,
    page * pageSize
  );

  if (loading) {
    return <LoadingState label={`Loading ${L.account.toLowerCase()}...`} />;
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h2 className="text-2xl font-bold text-gray-800">{L.account} ({students.length})</h2>
        {isAccountant && (
          <button
            onClick={() => setShowForm(!showForm)}
            className="bg-green-600 text-white px-4 py-2 rounded-lg hover:bg-green-700 flex items-center"
          >
            <Plus className="w-4 h-4 mr-2" />
            {L.addAccount}
          </button>
        )}
      </div>

      {showForm && (
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">{L.newAccount}</h3>
          <div className="grid grid-cols-2 gap-4">
            <input
              type="text"
              placeholder="First Name"
              value={form.first_name}
              onChange={(e) => setForm({...form, first_name: e.target.value})}
              className="border rounded px-3 py-2"
            />
            <input
              type="text"
              placeholder="Last Name"
              value={form.last_name}
              onChange={(e) => setForm({...form, last_name: e.target.value})}
              className="border rounded px-3 py-2"
            />
            <input
              type="tel"
              placeholder={L.contactPhonePlaceholder}
              value={form.parent_phone}
              onChange={(e) => setForm({...form, parent_phone: e.target.value})}
              className="border rounded px-3 py-2"
            />
            <input
              type="text"
              placeholder={L.classPlaceholder}
              value={form.class_name}
              onChange={(e) => setForm({...form, class_name: e.target.value})}
              className="border rounded px-3 py-2"
            />
            <input
              type="tel"
              placeholder={`${L.accountSingular} phone (optional)`}
              value={form.phone_number}
              onChange={(e) => setForm({...form, phone_number: e.target.value})}
              className="border rounded px-3 py-2 col-span-2"
            />
            <div className="col-span-2 flex space-x-2">
              <button 
                onClick={handleSubmit} 
                disabled={submitting}
                className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700 disabled:bg-gray-400"
              >
                {submitting ? 'Creating...' : `Create ${L.accountSingular}`}
              </button>
              <button 
                onClick={() => setShowForm(false)} 
                className="bg-gray-300 px-4 py-2 rounded hover:bg-gray-400"
              >
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}

      <div className="bg-white p-4 rounded-lg shadow">
        <div className="mb-4">
          <div className="relative">
            <Search className="absolute left-3 top-2.5 w-5 h-5 text-gray-400" />
            <input
              type="text"
              placeholder={L.searchPlaceholder}
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="pl-10 pr-4 py-2 border rounded-lg w-full"
            />
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">{L.accountSingular} ID</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Name</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">{L.classLabel}</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">{L.contactPhoneLabel}</th>
              </tr>
            </thead>
            <tbody>
              {pagedStudents.map((student) => (
                <tr key={student.id} className="border-t hover:bg-gray-50">
                  <td className="px-4 py-3 text-sm font-mono">{student.student_id}</td>
                  <td className="px-4 py-3 text-sm font-medium">
                    {student.first_name} {student.last_name}
                  </td>
                  <td className="px-4 py-3 text-sm">{student.class_name}</td>
                  <td className="px-4 py-3 text-sm">{student.parent_phone}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <Pagination
          totalItems={filteredStudents.length}
          pageSize={pageSize}
          currentPage={page}
          onPageChange={setPage}
          onPageSizeChange={setPageSize}
        />
      </div>
    </div>
  );
}

// ============================================================================
// CHARGES VIEW
// ============================================================================
function ChargesView({ api, showNotification, labels }) {
  const { user, isAccountant } = useAuth();
  const L = labels || getOrgLabels(user?.organization_type || 'school');
  const [charges, setCharges] = React.useState([]);
  const [students, setStudents] = React.useState([]);
  const [loading, setLoading] = React.useState(true);
  const [showForm, setShowForm] = React.useState(false);
  const [page, setPage] = React.useState(1);
  const [pageSize, setPageSize] = React.useState(10);
  const [form, setForm] = React.useState({ 
    student_id: '', 
    amount: '', 
    description: '', 
    term: '',
    invoice_number: '',
    due_date: ''
  });
  const [submitting, setSubmitting] = React.useState(false);

  React.useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      const [chargesData, studentsData] = await Promise.all([
        api.request('/charges'),
        api.request('/students')
      ]);
      setCharges(chargesData || []);
      setStudents(studentsData || []);
    } catch (err) {
      showNotification('Failed to load data: ' + err.message, 'error');
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async () => {
    if (!form.student_id || !form.amount || !form.description || !form.term) {
      showNotification('All fields are required', 'error');
      return;
    }

    setSubmitting(true);
    try {
      await api.request('/charges', {
        method: 'POST',
        body: JSON.stringify({
          student_id: parseInt(form.student_id),
          amount: parseFloat(form.amount),
          description: form.description,
          term: form.term,
          invoice_number: form.invoice_number || undefined,
          due_date: form.due_date || undefined
        })
      });
      showNotification(`${L.obligationSingular} created successfully`);
      setShowForm(false);
      setForm({ student_id: '', amount: '', description: '', term: '', invoice_number: '', due_date: '' });
      loadData();
    } catch (err) {
      showNotification(err.message, 'error');
    } finally {
      setSubmitting(false);
    }
  };

  React.useEffect(() => {
    setPage(1);
  }, [charges.length]);

  const totalPages = Math.max(1, Math.ceil(charges.length / pageSize));

  React.useEffect(() => {
    if (page > totalPages) setPage(totalPages);
  }, [page, totalPages]);

  const pagedCharges = charges.slice(
    (page - 1) * pageSize,
    page * pageSize
  );

  if (loading) {
    return <LoadingState label={`Loading ${L.obligation.toLowerCase()}...`} />;
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h2 className="text-2xl font-bold text-gray-800">{L.obligation} ({charges.length})</h2>
        {isAccountant && (
          <button
            onClick={() => setShowForm(!showForm)}
            className="bg-green-600 text-white px-4 py-2 rounded-lg hover:bg-green-700 flex items-center"
          >
            <Plus className="w-4 h-4 mr-2" />
            {L.addObligation}
          </button>
        )}
      </div>

      {showForm && (
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">{L.newObligation}</h3>
          <div className="grid grid-cols-2 gap-4">
            <select
              value={form.student_id}
              onChange={(e) => setForm({...form, student_id: e.target.value})}
              className="border rounded px-3 py-2"
            >
              <option value="">Select {L.accountSingular}</option>
              {students.map(s => (
                <option key={s.id} value={s.id}>
                  {s.first_name} {s.last_name} - {L.classLabel}: {s.class_name}
                </option>
              ))}
            </select>
            <input
              type="number"
              step="0.01"
              placeholder="Amount"
              value={form.amount}
              onChange={(e) => setForm({...form, amount: e.target.value})}
              className="border rounded px-3 py-2"
            />
            <input
              type="text"
              placeholder="Description"
              value={form.description}
              onChange={(e) => setForm({...form, description: e.target.value})}
              className="border rounded px-3 py-2"
            />
            <input
              type="text"
              placeholder={L.termPlaceholder}
              value={form.term}
              onChange={(e) => setForm({...form, term: e.target.value})}
              className="border rounded px-3 py-2"
            />
            <input
              type="text"
              placeholder={L.obligationIdLabel}
              value={form.invoice_number}
              onChange={(e) => setForm({...form, invoice_number: e.target.value})}
              className="border rounded px-3 py-2"
            />
            <input
              type="date"
              placeholder={L.dueDateLabel}
              value={form.due_date}
              onChange={(e) => setForm({...form, due_date: e.target.value})}
              className="border rounded px-3 py-2"
            />
            <div className="col-span-2 flex space-x-2">
              <button 
                onClick={handleSubmit}
                disabled={submitting}
                className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700 disabled:bg-gray-400"
              >
                {submitting ? 'Creating...' : `Create ${L.obligationSingular}`}
              </button>
              <button 
                onClick={() => setShowForm(false)} 
                className="bg-gray-300 px-4 py-2 rounded hover:bg-gray-400"
              >
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}

      <div className="bg-white p-4 rounded-lg shadow overflow-x-auto">
        <table className="w-full">
          <thead className="bg-gray-50">
            <tr>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">{L.obligationIdLabel}</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">{L.accountSingular}</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Description</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">{L.termLabel}</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">{L.dueDateLabel}</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Amount</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Balance</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Status</th>
            </tr>
          </thead>
          <tbody>
            {pagedCharges.map((charge) => (
              <tr key={charge.id} className="border-t hover:bg-gray-50">
                <td className="px-4 py-3 text-sm font-mono">{charge.invoice_number || charge.charge_id}</td>
                <td className="px-4 py-3 text-sm font-medium">{charge.student_name}</td>
                <td className="px-4 py-3 text-sm">{charge.description}</td>
                <td className="px-4 py-3 text-sm">{charge.term}</td>
                <td className="px-4 py-3 text-sm">
                  {charge.due_date ? new Date(charge.due_date).toLocaleDateString() : '-'}
                </td>
                <td className="px-4 py-3 text-sm font-medium">
                  GH₵ {(charge.charge_amount || 0).toFixed(2)}
                </td>
                <td className="px-4 py-3 text-sm">
                  GH₵ {(charge.balance || 0).toFixed(2)}
                </td>
                <td className="px-4 py-3">
                  <span className={`px-2 py-1 text-xs rounded-full ${
                    charge.status === 'allocated' ? 'bg-green-100 text-green-800' :
                    charge.status === 'partially_allocated' ? 'bg-yellow-100 text-yellow-800' :
                    'bg-red-100 text-red-800'
                  }`}>
                    {charge.status}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Pagination
        totalItems={charges.length}
        pageSize={pageSize}
        currentPage={page}
        onPageChange={setPage}
        onPageSizeChange={setPageSize}
      />
    </div>
  );
}

// ============================================================================
// PAYMENTS VIEW
// ============================================================================
function PaymentsView({ api, showNotification }) {
  const { isAccountant } = useAuth();
  const [payments, setPayments] = React.useState([]);
  const [loading, setLoading] = React.useState(true);
  const [showImport, setShowImport] = React.useState(false);
  const [provider, setProvider] = React.useState('MTN');
  const [file, setFile] = React.useState(null);
  const [importing, setImporting] = React.useState(false);
  const [expandedPayment, setExpandedPayment] = React.useState(null);
  const [allocations, setAllocations] = React.useState({});
  const [page, setPage] = React.useState(1);
  const [pageSize, setPageSize] = React.useState(10);
  const [confirmState, setConfirmState] = React.useState({
    open: false,
    allocationId: null,
    paymentId: null
  });

  React.useEffect(() => {
    loadPayments();
  }, []);

  const loadPayments = async () => {
    try {
      const data = await api.request('/payments');
      setPayments(data || []);
    } catch (err) {
      showNotification('Failed to load payments: ' + err.message, 'error');
    } finally {
      setLoading(false);
    }
  };

  const loadAllocations = async (paymentId) => {
    try {
      const data = await api.request(`/allocations/payment/${paymentId}`);
      setAllocations(prev => ({ ...prev, [paymentId]: data || [] }));
    } catch (err) {
      console.error('Failed to load allocations:', err);
    }
  };

  const toggleExpand = (paymentId) => {
    if (expandedPayment === paymentId) {
      setExpandedPayment(null);
    } else {
      setExpandedPayment(paymentId);
      if (!allocations[paymentId]) {
        loadAllocations(paymentId);
      }
    }
  };

  const requestUnallocate = (allocationId, paymentId) => {
    setConfirmState({ open: true, allocationId, paymentId });
  };

  const closeConfirm = () => {
    setConfirmState({ open: false, allocationId: null, paymentId: null });
  };

  const handleUnallocate = async () => {
    const { allocationId, paymentId } = confirmState;
    if (!allocationId || !paymentId) return;
    closeConfirm();
    try {
      await api.request('/reconciliation/unallocate', {
        method: 'POST',
        body: JSON.stringify({
          allocation_id: allocationId,
          unallocated_by: 'admin'
        })
      });
      showNotification('Allocation reversed successfully');
      loadAllocations(paymentId);
      loadPayments();
    } catch (err) {
      showNotification(err.message, 'error');
    }
  };

  const handleImport = async () => {
    if (!file) return;

    setImporting(true);
    const formData = new FormData();
    formData.append('file', file);
    formData.append('provider', provider);

    try {
      const data = await api.upload('/payments/import', formData);
      showNotification(`Imported ${data.imported} payments, skipped ${data.skipped} duplicates`);
      setShowImport(false);
      setFile(null);
      loadPayments();
    } catch (err) {
      showNotification(err.message, 'error');
    } finally {
      setImporting(false);
    }
  };

  React.useEffect(() => {
    setPage(1);
  }, [payments.length]);

  const totalPages = Math.max(1, Math.ceil(payments.length / pageSize));

  React.useEffect(() => {
    if (page > totalPages) setPage(totalPages);
  }, [page, totalPages]);

  const pagedPayments = payments.slice(
    (page - 1) * pageSize,
    page * pageSize
  );

  if (loading) {
    return <LoadingState label="Loading payments..." />;
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h2 className="text-2xl font-bold text-gray-800">Payments ({payments.length})</h2>
        {isAccountant && (
          <button
            onClick={() => setShowImport(!showImport)}
            className="bg-green-600 text-white px-4 py-2 rounded-lg hover:bg-green-700 flex items-center"
          >
            <Upload className="w-4 h-4 mr-2" />
            Import CSV
          </button>
        )}
      </div>

      {isAccountant && showImport && (
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">Import MoMo Payments</h3>
          <div className="space-y-4">
            <select
              value={provider}
              onChange={(e) => setProvider(e.target.value)}
              className="border rounded px-3 py-2 w-full"
            >
              <option value="MTN">MTN MoMo</option>
              <option value="VODAFONE">Vodafone Cash</option>
              <option value="AIRTELTIGO">AirtelTigo Money</option>
            </select>
            <input
              type="file"
              accept=".csv"
              onChange={(e) => setFile(e.target.files[0])}
              className="border rounded px-3 py-2 w-full"
            />
            <div className="flex space-x-2">
              <button
                onClick={handleImport}
                disabled={importing || !file}
                className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700 disabled:bg-gray-400"
              >
                {importing ? 'Importing...' : 'Import'}
              </button>
              <button 
                onClick={() => setShowImport(false)} 
                className="bg-gray-300 px-4 py-2 rounded hover:bg-gray-400"
              >
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}

      <div className="bg-white p-4 rounded-lg shadow overflow-x-auto">
        <table className="w-full">
          <thead className="bg-gray-50">
            <tr>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Transaction Ref</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Sender</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Amount</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Remaining</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Provider</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Status</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Actions</th>
            </tr>
          </thead>
          <tbody>
            {pagedPayments.map((payment) => (
              <React.Fragment key={payment.id}>
                <tr className="border-t hover:bg-gray-50">
                  <td className="px-4 py-3 text-sm font-mono">{payment.transaction_ref}</td>
                  <td className="px-4 py-3 text-sm">
                    <div>{payment.sender_name || 'N/A'}</div>
                    <div className="text-xs text-gray-500">{payment.sender_phone || ''}</div>
                  </td>
                  <td className="px-4 py-3 text-sm font-medium">GH₵ {(payment.payment_amount || 0).toFixed(2)}</td>
                  <td className="px-4 py-3 text-sm">GH₵ {(payment.remaining || 0).toFixed(2)}</td>
                  <td className="px-4 py-3 text-sm">
                    <span className="px-2 py-1 bg-blue-100 text-blue-800 text-xs rounded">
                      {payment.provider}
                    </span>
                  </td>
                  <td className="px-4 py-3">
                    <span className={`px-2 py-1 text-xs rounded-full ${
                      payment.status === 'allocated' ? 'bg-green-100 text-green-800' :
                      payment.status === 'partially_allocated' ? 'bg-yellow-100 text-yellow-800' :
                      'bg-red-100 text-red-800'
                    }`}>
                      {payment.status}
                    </span>
                  </td>
                  <td className="px-4 py-3">
                    {payment.status !== 'unmatched' && (
                      <button
                        onClick={() => toggleExpand(payment.id)}
                        className="text-blue-600 hover:text-blue-800 text-sm"
                      >
                        {expandedPayment === payment.id ? 'Hide ▲' : 'View ▼'}
                      </button>
                    )}
                  </td>
                </tr>
                
                {expandedPayment === payment.id && (
                  <tr>
                    <td colSpan="7" className="px-4 py-4 bg-gray-50">
                      <div className="ml-8">
                        <h4 className="font-semibold text-sm mb-3">Allocation History</h4>
                        {allocations[payment.id]?.length > 0 ? (
                          <div className="space-y-2">
                            {allocations[payment.id].map((allocation) => (
                              <div key={allocation.id} className="flex items-center justify-between bg-white p-3 rounded border">
                                <div className="flex-1 flex gap-4">
                                  <span className="text-sm"><strong>Charge:</strong> {allocation.charge_id}</span>
                                  <span className="text-sm font-bold text-green-600">GH₵ {(allocation.amount || 0).toFixed(2)}</span>
                                  <span className="text-sm text-gray-500">{new Date(allocation.allocated_at).toLocaleString()}</span>
                                </div>
                                {isAccountant && (
                                  <button
                                    onClick={() => requestUnallocate(allocation.id, payment.id)}
                                    className="ml-4 px-3 py-1 bg-red-50 text-red-600 hover:bg-red-100 rounded text-sm flex items-center"
                                  >
                                    <RotateCcw className="w-3 h-3 mr-1" />
                                    Reverse
                                  </button>
                                )}
                              </div>
                            ))}
                          </div>
                        ) : (
                          <div className="text-sm text-gray-500">No allocations found</div>
                        )}
                      </div>
                    </td>
                  </tr>
                )}
              </React.Fragment>
            ))}
          </tbody>
        </table>
      </div>

      <Pagination
        totalItems={payments.length}
        pageSize={pageSize}
        currentPage={page}
        onPageChange={setPage}
        onPageSizeChange={setPageSize}
      />

      {isAccountant && (
        <ConfirmDialog
          open={confirmState.open}
          title="Reverse allocation?"
          message="This will create a reversal entry in the ledger. Continue?"
          confirmLabel="Reverse"
          cancelLabel="Cancel"
          onConfirm={handleUnallocate}
          onCancel={closeConfirm}
        />
      )}
    </div>
  );
}

// ============================================================================
// RECONCILIATION VIEW (AI MATCHING)
// ============================================================================
function ReconciliationView({ api, showNotification }) {
  const { isAccountant } = useAuth();
  const [payments, setPayments] = React.useState([]);
  const [selectedPayment, setSelectedPayment] = React.useState(null);
  const [matches, setMatches] = React.useState([]);
  const [loading, setLoading] = React.useState(true);
  const [matching, setMatching] = React.useState(false);
  const [autoAllocating, setAutoAllocating] = React.useState(false);
  const [autoConfirmOpen, setAutoConfirmOpen] = React.useState(false);
  const [splitAllocations, setSplitAllocations] = React.useState({});

  React.useEffect(() => {
    if (!isAccountant) {
      setLoading(false);
      return;
    }
    loadPayments();
  }, [isAccountant]);

  const loadPayments = async () => {
    try {
      const data = await api.request('/payments');
      setPayments(data || []);
    } catch (err) {
      showNotification('Failed to load payments: ' + err.message, 'error');
    } finally {
      setLoading(false);
    }
  };

  const unmatchedPayments = payments.filter(p => 
    p.status === 'unmatched' || p.status === 'partially_allocated'
  );

  const getMatches = async (paymentId) => {
    setMatching(true);
    try {
      const data = await api.request(`/reconciliation/matches/${paymentId}`);
      setMatches(data || []);
    } catch (err) {
      showNotification(err.message, 'error');
      setMatches([]);
    } finally {
      setMatching(false);
    }
  };

  const handleSelectPayment = (payment) => {
    setSelectedPayment(payment);
    getMatches(payment.id);
  };

  const handleAllocate = async (chargeId, amount) => {
    try {
      await api.request('/reconciliation/allocate', {
        method: 'POST',
        body: JSON.stringify({
          payment_id: selectedPayment.id,
          charge_id: chargeId,
          amount: amount,
          allocated_by: 'admin'
        })
      });
      showNotification('Payment allocated successfully! 🎉');
      setSelectedPayment(null);
      setMatches([]);
      setSplitAllocations({});
      loadPayments();
    } catch (err) {
      showNotification(err.message, 'error');
    }
  };

  React.useEffect(() => {
    if (!selectedPayment) {
      setSplitAllocations({});
      return;
    }
    const defaults = {};
    matches.forEach((m) => {
      const suggested = Math.min(selectedPayment.remaining || 0, m.charge.balance || 0);
      defaults[m.charge_id] = {
        selected: false,
        amount: suggested.toFixed(2)
      };
    });
    setSplitAllocations(defaults);
  }, [matches, selectedPayment]);

  const updateSplit = (chargeId, updates) => {
    setSplitAllocations(prev => ({
      ...prev,
      [chargeId]: { ...(prev[chargeId] || {}), ...updates }
    }));
  };

  const splitTotal = Object.values(splitAllocations).reduce((sum, item) => {
    if (!item?.selected) return sum;
    const val = parseFloat(item.amount || '0');
    return sum + (isNaN(val) ? 0 : val);
  }, 0);

  const handleSplitAllocate = async () => {
    const allocations = Object.entries(splitAllocations)
      .filter(([, item]) => item?.selected)
      .map(([chargeId, item]) => ({
        charge_id: parseInt(chargeId, 10),
        amount: parseFloat(item.amount || '0')
      }))
      .filter(a => a.charge_id && a.amount > 0);

    if (allocations.length === 0) {
      showNotification('Select at least one allocation', 'error');
      return;
    }
    if (splitTotal > (selectedPayment?.remaining || 0)) {
      showNotification('Split total exceeds payment remaining', 'error');
      return;
    }

    try {
      const res = await api.request('/reconciliation/allocate-batch', {
        method: 'POST',
        body: JSON.stringify({
          payment_id: selectedPayment.id,
          allocations,
          allocated_by: 'admin'
        })
      });
      if (res.failed > 0) {
        showNotification(`Allocated ${res.allocated}, ${res.failed} failed`, 'warning');
      } else {
        showNotification('Split allocation completed');
      }
      setSelectedPayment(null);
      setMatches([]);
      setSplitAllocations({});
      loadPayments();
    } catch (err) {
      showNotification(err.message, 'error');
    }
  };

  const handleAutoAllocate = async () => {
    setAutoAllocating(true);
    try {
      const res = await api.request('/reconciliation/auto-allocate', {
        method: 'POST',
        body: JSON.stringify({ threshold: 80, max_payments: 0, allocated_by: 'system' })
      });
      showNotification(
        `Auto-allocated ${res.allocations_created} across ${res.payments_allocated} payments`
      );
      if (res.errors && res.errors.length > 0) {
        showNotification(`Auto-allocate warnings: ${res.errors.length}`, 'warning');
      }
      loadPayments();
    } catch (err) {
      showNotification(err.message, 'error');
    } finally {
      setAutoAllocating(false);
      setAutoConfirmOpen(false);
    }
  };

  if (loading) {
    return <LoadingState label="Loading reconciliation..." />;
  }

  if (!isAccountant) {
    return <div className="text-center py-8 text-gray-600">Read-only role: reconciliation actions are not available.</div>;
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold text-gray-800">AI Reconciliation</h2>
        <div className="flex items-center space-x-3 text-sm text-gray-600">
          <div className="flex items-center space-x-2">
            <Zap className="w-4 h-4 text-yellow-500" />
            <span>AI-Powered Matching</span>
          </div>
          <button
            onClick={() => setAutoConfirmOpen(true)}
            disabled={autoAllocating}
            className="bg-green-600 text-white px-3 py-1 rounded text-xs hover:bg-green-700 disabled:bg-gray-400"
          >
            {autoAllocating ? 'Auto-allocating...' : 'Auto-Allocate 80%+'}
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">
            Unmatched Payments ({unmatchedPayments.length})
          </h3>
          <div className="space-y-2 max-h-96 overflow-y-auto">
            {unmatchedPayments.map((payment) => (
              <button
                key={payment.id}
                onClick={() => handleSelectPayment(payment)}
                className={`w-full text-left p-4 rounded border-2 transition ${
                  selectedPayment?.id === payment.id
                    ? 'border-green-500 bg-green-50'
                    : 'border-gray-200 hover:border-green-300'
                }`}
              >
                <div className="flex justify-between items-start">
                  <div>
                    <p className="font-medium text-sm">{payment.sender_name || 'Unknown'}</p>
                    <p className="text-xs text-gray-600">{payment.transaction_ref}</p>
                    {payment.sender_phone && (
                      <p className="text-xs text-gray-600">{payment.sender_phone}</p>
                    )}
                  </div>
                  <div className="text-right">
                    <p className="font-bold text-green-600">
                      GH₵ {(payment.remaining || 0).toFixed(2)}
                    </p>
                    <p className="text-xs text-gray-500">{payment.provider}</p>
                  </div>
                </div>
              </button>
            ))}
            {unmatchedPayments.length === 0 && (
              <div className="text-center py-8 text-gray-500">
                <CheckCircle className="w-12 h-12 mx-auto mb-2 text-green-500" />
                <p>All payments matched!</p>
              </div>
            )}
          </div>
        </div>

        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">
            {selectedPayment ? 'AI Match Suggestions' : 'Select a payment'}
          </h3>
          {matching && (
            <div className="text-center py-8">
              <div className="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-green-600"></div>
              <p className="mt-2 text-sm text-gray-600">Finding matches...</p>
            </div>
          )}
          {!matching && selectedPayment && matches.length === 0 && (
            <div className="text-center py-8 text-gray-500">
              <AlertCircle className="w-12 h-12 mx-auto mb-2" />
              <p>No matches found</p>
            </div>
          )}
          {!matching && matches.length > 0 && (
            <div className="space-y-3 max-h-96 overflow-y-auto">
              {matches.map((match) => (
                <div key={match.charge_id} className="p-4 border rounded hover:bg-gray-50">
                  <div className="flex justify-between items-start mb-2">
                    <div>
                      <p className="font-medium text-sm">{match.charge.student_name}</p>
                      <p className="text-xs text-gray-600">{match.charge.description}</p>
                      <p className="text-xs text-gray-500">{match.charge.term}</p>
                    </div>
                    <div className="text-right">
                      <p className="font-bold">GH₵ {(match.charge.balance || 0).toFixed(2)}</p>
                      <p className={`text-xs font-medium ${
                        match.confidence >= 60 ? 'text-green-600' :
                        match.confidence >= 40 ? 'text-yellow-600' : 'text-gray-600'
                      }`}>
                        {(match.confidence || 0).toFixed(0)}% match
                      </p>
                    </div>
                  </div>
                  <p className="text-xs text-gray-500 mb-3 italic">{match.reasoning}</p>
                  <div className="flex items-center justify-between mb-3">
                    <label className="flex items-center space-x-2 text-xs text-gray-600">
                      <input
                        type="checkbox"
                        checked={!!splitAllocations[match.charge_id]?.selected}
                        onChange={(e) => updateSplit(match.charge_id, { selected: e.target.checked })}
                      />
                      <span>Add to split</span>
                    </label>
                    <input
                      type="number"
                      step="0.01"
                      min="0"
                      value={splitAllocations[match.charge_id]?.amount || ''}
                      onChange={(e) => updateSplit(match.charge_id, { amount: e.target.value })}
                      className="border rounded px-2 py-1 text-xs w-24"
                    />
                  </div>
                  <button
                    onClick={() => handleAllocate(
                      match.charge_id, 
                      Math.min(selectedPayment.remaining, match.charge.balance)
                    )}
                    className="w-full bg-green-600 text-white px-3 py-2 rounded text-sm hover:bg-green-700 flex items-center justify-center"
                  >
                    <CheckCircle className="w-4 h-4 mr-2" />
                    Allocate GH₵ {Math.min(selectedPayment.remaining || 0, match.charge.balance || 0).toFixed(2)}
                  </button>
                </div>
              ))}
            </div>
          )}
          {selectedPayment && matches.length > 0 && (
            <div className="mt-4 border-t pt-4">
              <div className="flex items-center justify-between text-sm mb-2">
                <span>Split total:</span>
                <span className={splitTotal > (selectedPayment.remaining || 0) ? 'text-red-600' : 'text-gray-700'}>
                  GH₵ {splitTotal.toFixed(2)} / GH₵ {(selectedPayment.remaining || 0).toFixed(2)}
                </span>
              </div>
              <button
                onClick={handleSplitAllocate}
                disabled={splitTotal <= 0 || splitTotal > (selectedPayment.remaining || 0)}
                className="w-full bg-blue-600 text-white px-3 py-2 rounded text-sm hover:bg-blue-700 disabled:bg-gray-400"
              >
                Allocate Selected (Split)
              </button>
            </div>
          )}
        </div>
      </div>

      <ConfirmDialog
        open={autoConfirmOpen}
        title="Auto-allocate high confidence matches?"
        message="This will allocate all matches with 80%+ confidence for unmatched payments. Continue?"
        confirmLabel="Run Auto-Allocate"
        cancelLabel="Cancel"
        onConfirm={handleAutoAllocate}
        onCancel={() => setAutoConfirmOpen(false)}
      />

    </div>
  );
}

// ============================================================================
// BULK OPERATIONS VIEW
// ============================================================================
function BulkOperationsView({ api, showNotification, labels }) {
  const { user, isAccountant } = useAuth();
  const L = labels || getOrgLabels(user?.organization_type || 'school');
  const [tab, setTab] = React.useState('students');
  const [file, setFile] = React.useState(null);
  const [uploading, setUploading] = React.useState(false);
  const [result, setResult] = React.useState(null);

  const downloadStudentTemplate = () => {
    const csv = 'FirstName,LastName,ParentPhone,ClassName,StudentPhone\nJohn,Doe,0241234567,Primary 6,\nJane,Smith,0541234567,Primary 5,0541234568';
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'students_template.csv';
    a.click();
  };

  const downloadChargeTemplate = () => {
    const csv = 'StudentID,Amount,Description,Term\n1,1200.00,Tuition Fee,2025-T1\n2,1200.00,Tuition Fee,2025-T1';
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'charges_template.csv';
    a.click();
  };

  const handleStudentUpload = async () => {
    if (!file) {
      showNotification('Select a file first', 'error');
      return;
    }
    setUploading(true);
    const formData = new FormData();
    formData.append('file', file);
    try {
      const data = await api.upload('/bulk/students/import', formData);
      setResult(data);
      if (data.success > 0) showNotification(`Imported ${data.success} students!`);
      if (data.failed > 0) showNotification(`${data.failed} failed`, 'error');
    } catch (err) {
      showNotification(err.message, 'error');
    } finally {
      setUploading(false);
    }
  };

  const handleChargeUpload = async () => {
    if (!file) {
      showNotification('Select a file first', 'error');
      return;
    }
    setUploading(true);
    const formData = new FormData();
    formData.append('file', file);
    try {
      const data = await api.upload('/bulk/charges/import', formData);
      setResult(data);
      if (data.success > 0) showNotification(`Created ${data.success} charges!`);
      if (data.failed > 0) showNotification(`${data.failed} failed`, 'error');
    } catch (err) {
      showNotification(err.message, 'error');
    } finally {
      setUploading(false);
    }
  };

  if (!isAccountant) {
    return <div className="text-center py-8 text-gray-600">Read-only role: bulk operations are not available.</div>;
  }

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold">Bulk Operations</h2>
      
      <div className="flex space-x-4">
        <button 
          onClick={() => { setTab('students'); setResult(null); }} 
          className={`px-4 py-2 rounded ${tab === 'students' ? 'bg-green-600 text-white' : 'bg-gray-200'}`}
        >
          {L.bulkAccounts}
        </button>
        <button 
          onClick={() => { setTab('charges'); setResult(null); }} 
          className={`px-4 py-2 rounded ${tab === 'charges' ? 'bg-green-600 text-white' : 'bg-gray-200'}`}
        >
          {L.bulkObligations}
        </button>
        <button 
          onClick={() => { setTab('class'); setResult(null); }} 
          className={`px-4 py-2 rounded ${tab === 'class' ? 'bg-green-600 text-white' : 'bg-gray-200'}`}
        >
          {user?.organization_type === 'business' ? 'Invoice Department' : 'Charge Class'}
        </button>
      </div>

      {tab === 'students' && (
        <div className="bg-white p-6 rounded-lg shadow space-y-4">
          <h3 className="text-lg font-semibold">{L.uploadAccounts}</h3>
          <button 
            onClick={downloadStudentTemplate} 
            className="text-blue-600 text-sm hover:underline flex items-center"
          >
            <Download className="w-4 h-4 mr-1" />
            Download Template
          </button>
          <div className="bg-blue-50 p-3 rounded text-sm">
            <strong>Format:</strong> FirstName, LastName, {L.bulkFormatContact}, {L.bulkFormatGroup}, {L.accountSingular}Phone (optional)
          </div>
          <input 
            type="file" 
            accept=".csv" 
            onChange={(e) => setFile(e.target.files[0])} 
            className="border rounded px-3 py-2 w-full" 
          />
          <button 
            onClick={handleStudentUpload} 
            disabled={uploading} 
            className="bg-green-600 text-white px-6 py-2 rounded hover:bg-green-700 disabled:bg-gray-400"
          >
            {uploading ? 'Uploading...' : `Upload ${L.account}`}
          </button>
        </div>
      )}

      {tab === 'charges' && (
        <div className="bg-white p-6 rounded-lg shadow space-y-4">
          <h3 className="text-lg font-semibold">{L.uploadObligations}</h3>
          <button 
            onClick={downloadChargeTemplate} 
            className="text-blue-600 text-sm hover:underline flex items-center"
          >
            <Download className="w-4 h-4 mr-1" />
            Download Template
          </button>
          <div className="bg-blue-50 p-3 rounded text-sm">
            <strong>Format:</strong> {L.accountSingular}ID (database ID or code), Amount, Description, {L.bulkFormatPeriod}
          </div>
          <input 
            type="file" 
            accept=".csv" 
            onChange={(e) => setFile(e.target.files[0])} 
            className="border rounded px-3 py-2 w-full" 
          />
          <button 
            onClick={handleChargeUpload} 
            disabled={uploading} 
            className="bg-green-600 text-white px-6 py-2 rounded hover:bg-green-700 disabled:bg-gray-400"
          >
            {uploading ? 'Uploading...' : `Upload ${L.obligation}`}
          </button>
        </div>
      )}

      {tab === 'class' && (
        <ClassChargeForm api={api} showNotification={showNotification} labels={L} />
      )}

      {result && (
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">Results</h3>
          <div className="grid grid-cols-3 gap-4">
            <div className="bg-blue-50 p-4 rounded text-center">
              <p className="text-sm">Total</p>
              <p className="text-2xl font-bold">{result.total}</p>
            </div>
            <div className="bg-green-50 p-4 rounded text-center">
              <p className="text-sm">Success</p>
              <p className="text-2xl font-bold text-green-600">{result.success}</p>
            </div>
            <div className="bg-red-50 p-4 rounded text-center">
              <p className="text-sm">Failed</p>
              <p className="text-2xl font-bold text-red-600">{result.failed}</p>
            </div>
          </div>
          {result.errors && result.errors.length > 0 && (
            <div className="mt-4 bg-red-50 p-3 rounded max-h-40 overflow-y-auto">
              {result.errors.map((e, i) => (
                <p key={i} className="text-sm text-red-700">{e}</p>
              ))}
            </div>
          )}
          <p className="mt-4 text-sm text-gray-600">{result.details}</p>
        </div>
      )}
    </div>
  );
}

function ClassChargeForm({ api, showNotification, labels }) {
  const { user } = useAuth();
  const L = labels || getOrgLabels(user?.organization_type || 'school');
  const [className, setClassName] = React.useState('');
  const [amount, setAmount] = React.useState('');
  const [description, setDescription] = React.useState('');
  const [term, setTerm] = React.useState('');
  const [creating, setCreating] = React.useState(false);

  const handleSubmit = async () => {
    if (!className || !amount || !description || !term) {
      showNotification('All fields are required', 'error');
      return;
    }

    setCreating(true);
    try {
      const data = await api.request('/bulk/charges/class', {
        method: 'POST',
        body: JSON.stringify({
          class_name: className,
          amount: parseFloat(amount),
          description: description,
          term: term
        })
      });
      showNotification(data.details);
      setClassName('');
      setAmount('');
      setDescription('');
      setTerm('');
    } catch (err) {
      showNotification(err.message, 'error');
    } finally {
      setCreating(false);
    }
  };

  return (
    <div className="bg-white p-6 rounded-lg shadow space-y-4">
      <h3 className="text-lg font-semibold">
        {user?.organization_type === 'business' ? 'Create Invoices for Entire Department' : 'Create Charges for Entire Class'}
      </h3>
      
      <div>
        <label className="block text-sm font-medium mb-1">{L.classLabel}</label>
        <input
          type="text"
          placeholder={user?.organization_type === 'business' ? 'e.g., Sales' : 'e.g., Primary 6'}
          value={className}
          onChange={(e) => setClassName(e.target.value)}
          className="border rounded px-3 py-2 w-full"
        />
      </div>

      <div>
        <label className="block text-sm font-medium mb-1">Amount (GH₵)</label>
        <input
          type="number"
          step="0.01"
          placeholder="1200.00"
          value={amount}
          onChange={(e) => setAmount(e.target.value)}
          className="border rounded px-3 py-2 w-full"
        />
      </div>

      <div>
        <label className="block text-sm font-medium mb-1">Description</label>
        <input
          type="text"
          placeholder="Tuition Fee - Term 1"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          className="border rounded px-3 py-2 w-full"
        />
      </div>

      <div>
        <label className="block text-sm font-medium mb-1">Term</label>
        <input
          type="text"
          placeholder="2025-T1"
          value={term}
          onChange={(e) => setTerm(e.target.value)}
          className="border rounded px-3 py-2 w-full"
        />
      </div>

      <button
        onClick={handleSubmit}
        disabled={creating}
        className="bg-green-600 text-white px-6 py-2 rounded hover:bg-green-700 disabled:bg-gray-400 w-full"
      >
        {creating
          ? `Creating ${L.obligation}...`
          : (user?.organization_type === 'business' ? 'Create Invoices for Department' : 'Create Charges for Class')}
      </button>

      <div className="bg-blue-50 p-3 rounded text-sm">
        <p className="font-medium mb-1">How it works:</p>
        <p>
          {user?.organization_type === 'business'
            ? 'Enter the department and this will create the same invoice for all customers in that department.'
            : 'Enter the class name and this will create the same charge for all students in that class.'}
        </p>
      </div>
    </div>
  );
}

// ============================================================================
// PARENT PORTAL
// ============================================================================
function ParentPortal({ showNotification }) {
  const { parentToken, parentStudent, parentStudents, portalContext, logout } = useParentAuth();
  const api = new ParentApiClient(() => parentToken, logout);
  const [student, setStudent] = React.useState(parentStudent);
  const [students, setStudents] = React.useState(parentStudents || []);
  const [selectedStudentId, setSelectedStudentId] = React.useState(parentStudent?.id || '');
  const [balance, setBalance] = React.useState(0);
  const [payments, setPayments] = React.useState([]);
  const [receipts, setReceipts] = React.useState([]);
  const [loading, setLoading] = React.useState(true);
  const [sendingStatement, setSendingStatement] = React.useState(false);
  const [initiatePaymentLoading, setInitiatePaymentLoading] = React.useState(false);
  const [payAmount, setPayAmount] = React.useState('');
  const [payDescription, setPayDescription] = React.useState('');
  const [paymentPage, setPaymentPage] = React.useState(1);
  const [paymentPageSize, setPaymentPageSize] = React.useState(10);
  const [receiptPage, setReceiptPage] = React.useState(1);
  const [receiptPageSize, setReceiptPageSize] = React.useState(10);
  const isBusinessPortal = portalContext?.organization_type === 'business';
  const portalTitle = portalContext?.portal_title || (isBusinessPortal ? 'Customer Portal' : 'Parent Portal');

  React.useEffect(() => {
    setStudent(parentStudent);
    if (parentStudent?.id) setSelectedStudentId(parentStudent.id);
  }, [parentStudent]);

  React.useEffect(() => {
    setStudents(parentStudents || []);
  }, [parentStudents]);

  const loadData = async () => {
    setLoading(true);
    try {
      const q = selectedStudentId ? `?student_id=${selectedStudentId}` : '';
      const [me, paymentsData, receiptsData] = await Promise.all([
        api.request(`/portal/me${q}`),
        api.request(`/portal/payments${q}`),
        api.request(`/portal/receipts${q}`)
      ]);
      setStudent(me.student || parentStudent);
      setBalance(me.balance || 0);
      setStudents(me.students || parentStudents || []);
      if (!selectedStudentId && me.student?.id) {
        setSelectedStudentId(me.student.id);
      }
      setPayments(paymentsData || []);
      setReceipts(receiptsData || []);
    } catch (err) {
      showNotification(err.message || 'Failed to load parent data', 'error');
    } finally {
      setLoading(false);
    }
  };

  React.useEffect(() => {
    loadData();
  }, [selectedStudentId]);

  const requestStatement = async () => {
    setSendingStatement(true);
    try {
      const q = selectedStudentId ? `?student_id=${selectedStudentId}` : '';
      await api.request(`/portal/request-statement${q}`, { method: 'POST' });
      showNotification('Statement sent via WhatsApp');
    } catch (err) {
      showNotification(err.message || 'Failed to send statement', 'error');
    } finally {
      setSendingStatement(false);
    }
  };

  React.useEffect(() => {
    if (balance > 0 && payAmount === '') setPayAmount(balance.toFixed(2));
  }, [balance]);

  const initiatePayment = async () => {
    const amount = parseFloat(payAmount);
    if (!amount || amount <= 0) {
      showNotification('Enter a valid amount', 'error');
      return;
    }
    setInitiatePaymentLoading(true);
    try {
      const q = selectedStudentId ? `?student_id=${selectedStudentId}` : '';
      const data = await api.request(`/portal/initiate-payment${q}`, {
        method: 'POST',
        body: JSON.stringify({ amount, description: payDescription || undefined })
      });
      if (data.checkout_url) {
        window.open(data.checkout_url, '_blank');
        showNotification('Complete your payment in the new tab');
      } else {
        showNotification(data.message || 'Payment initiated', 'info');
      }
    } catch (err) {
      showNotification(err.message || 'Could not start payment', 'error');
    } finally {
      setInitiatePaymentLoading(false);
    }
  };

  const openStatementPdf = async () => {
    if (!parentToken) {
      showNotification('Session expired', 'error');
      return;
    }
    try {
      const q = selectedStudentId ? `?student_id=${selectedStudentId}` : '';
      const res = await fetch(`${API_URL}/portal/statement-pdf${q}`, {
        headers: { Authorization: `Bearer ${parentToken}` }
      });
      if (!res.ok) throw new Error('Failed to load statement');
      const html = await res.text();
      const w = window.open('', '_blank');
      w.document.write(html);
      w.document.close();
      showNotification('Statement opened in new tab. Use Print → Save as PDF to save.');
    } catch (err) {
      showNotification(err.message || 'Failed to open statement', 'error');
    }
  };

  const openAllHistoryPdf = async () => {
    if (!parentToken) {
      showNotification('Session expired', 'error');
      return;
    }
    try {
      const res = await fetch(`${API_URL}/portal/statement-pdf-all`, {
        headers: { Authorization: `Bearer ${parentToken}` }
      });
      if (!res.ok) throw new Error('Failed to load payment history');
      const html = await res.text();
      const w = window.open('', '_blank');
      w.document.write(html);
      w.document.close();
      showNotification('All payment history opened in new tab. Use Print -> Save as PDF to save.');
    } catch (err) {
      showNotification(err.message || 'Failed to open all payment history', 'error');
    }
  };

  const openReceipt = async (allocationDbId) => {
    if (!parentToken) {
      showNotification('Session expired', 'error');
      return;
    }
    try {
      const res = await fetch(`${API_URL}/portal/receipts/${allocationDbId}`, {
        headers: { Authorization: `Bearer ${parentToken}` }
      });
      if (!res.ok) throw new Error('Failed to load receipt');
      const html = await res.text();
      const w = window.open('', '_blank');
      w.document.write(html);
      w.document.close();
    } catch (err) {
      showNotification(err.message || 'Failed to open receipt', 'error');
    }
  };

  React.useEffect(() => {
    setPaymentPage(1);
  }, [payments.length]);

  React.useEffect(() => {
    setReceiptPage(1);
  }, [receipts.length]);

  const pagedPayments = payments.slice(
    (paymentPage - 1) * paymentPageSize,
    paymentPage * paymentPageSize
  );
  const pagedReceipts = receipts.slice(
    (receiptPage - 1) * receiptPageSize,
    receiptPage * receiptPageSize
  );

  if (loading) {
    return <LoadingState label={`Loading ${portalTitle.toLowerCase()}...`} />;
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-green-600 text-white shadow-lg">
        <div className="max-w-7xl mx-auto px-4 py-4 flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold">{portalTitle}</h1>
            <p className="text-green-100 text-sm">{portalContext?.organization_name || 'KoboTrack'}</p>
          </div>
          <button
            onClick={logout}
            className="bg-green-700 hover:bg-green-800 px-4 py-2 rounded"
          >
            Logout
          </button>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 py-8 space-y-6">
        <div className="bg-white p-6 rounded-lg shadow flex items-center justify-between">
          <div>
            <h2 className="text-xl font-semibold text-gray-800">
              {student ? `${student.first_name} ${student.last_name}` : (isBusinessPortal ? 'Customer' : 'Student')}
            </h2>
            <p className="text-sm text-gray-600">{student?.class_name || ''}</p>
            {students.length > 1 && (
              <div className="mt-2">
                <label className="block text-xs text-gray-500 mb-1">{isBusinessPortal ? 'Select customer' : 'Select child'}</label>
                <select
                  value={selectedStudentId || ''}
                  onChange={(e) => setSelectedStudentId(parseInt(e.target.value, 10))}
                  className="border rounded px-2 py-1 text-sm"
                >
                  {students.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.first_name} {s.last_name} ({s.student_id})
                    </option>
                  ))}
                </select>
              </div>
            )}
          </div>
          <div className="text-right">
            <p className="text-sm text-gray-600">Outstanding Balance</p>
            <p className="text-2xl font-bold text-green-700">GH₵ {balance.toFixed(2)}</p>
          </div>
        </div>

        <div className="bg-white p-4 rounded-lg shadow space-y-4">
          <h3 className="text-lg font-semibold">Pay with MoMo</h3>
          <p className="text-sm text-gray-600">Start a mobile money payment. You will be redirected to complete it on your phone.</p>
          <div className="flex flex-wrap items-end gap-3">
            <div>
              <label className="block text-xs text-gray-500 mb-1">Amount (GH₵)</label>
              <input
                type="number"
                min="0.01"
                step="0.01"
                value={payAmount}
                onChange={(e) => setPayAmount(e.target.value)}
                placeholder={balance > 0 ? balance.toFixed(2) : '0.00'}
                className="border rounded px-3 py-2 w-32"
              />
            </div>
            <div className="flex-1 min-w-[200px]">
              <label className="block text-xs text-gray-500 mb-1">Description (optional)</label>
              <input
                type="text"
                value={payDescription}
                onChange={(e) => setPayDescription(e.target.value)}
                placeholder="e.g. Term 1 fees"
                className="border rounded px-3 py-2 w-full"
              />
            </div>
            <button
              onClick={initiatePayment}
              disabled={initiatePaymentLoading}
              className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700 disabled:bg-gray-400"
            >
              {initiatePaymentLoading ? 'Starting...' : 'Pay with MoMo'}
            </button>
          </div>
        </div>

        <div className="flex flex-wrap justify-end gap-2">
          <button
            onClick={openAllHistoryPdf}
            className="bg-gray-900 text-white px-4 py-2 rounded hover:bg-black"
          >
            Download all payments (PDF)
          </button>
          <button
            onClick={openStatementPdf}
            className="bg-gray-700 text-white px-4 py-2 rounded hover:bg-gray-800"
          >
            Download statement (PDF)
          </button>
          <button
            onClick={requestStatement}
            disabled={sendingStatement}
            className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700 disabled:bg-gray-400"
          >
            {sendingStatement ? 'Sending...' : 'Request Statement via WhatsApp'}
          </button>
        </div>

        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-3">Payment History</h3>
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Date</th>
                  <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Description</th>
                  <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Amount</th>
                  <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Provider</th>
                  <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Transaction Ref</th>
                </tr>
              </thead>
              <tbody>
                {pagedPayments.map((p, idx) => (
                  <tr key={`${p.allocation_id}-${idx}`} className="border-t hover:bg-gray-50">
                    <td className="px-4 py-3 text-sm">{new Date(p.payment_date).toLocaleDateString()}</td>
                    <td className="px-4 py-3 text-sm">{p.description}</td>
                    <td className="px-4 py-3 text-sm font-medium">GH₵ {Number(p.amount || 0).toFixed(2)}</td>
                    <td className="px-4 py-3 text-sm">{p.provider}</td>
                    <td className="px-4 py-3 text-sm font-mono">{p.transaction_ref}</td>
                  </tr>
                ))}
                {pagedPayments.length === 0 && (
                  <tr>
                    <td colSpan="5" className="px-4 py-4 text-sm text-gray-500">No payment history found.</td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <Pagination
            totalItems={payments.length}
            pageSize={paymentPageSize}
            currentPage={paymentPage}
            onPageChange={setPaymentPage}
            onPageSizeChange={setPaymentPageSize}
          />
        </div>

        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-3">Receipts</h3>
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Date</th>
                  <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Amount</th>
                  <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Receipt</th>
                </tr>
              </thead>
              <tbody>
                {pagedReceipts.map((r, idx) => (
                  <tr key={`${r.allocation_id}-${idx}`} className="border-t hover:bg-gray-50">
                    <td className="px-4 py-3 text-sm">{new Date(r.payment_date).toLocaleDateString()}</td>
                    <td className="px-4 py-3 text-sm font-medium">GH₵ {Number(r.amount || 0).toFixed(2)}</td>
                    <td className="px-4 py-3 text-sm">
                      <button
                        type="button"
                        onClick={() => openReceipt(r.allocation_db_id)}
                        className="text-blue-600 hover:underline"
                      >
                        Download
                      </button>
                    </td>
                  </tr>
                ))}
                {pagedReceipts.length === 0 && (
                  <tr>
                    <td colSpan="3" className="px-4 py-4 text-sm text-gray-500">No receipts available.</td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <Pagination
            totalItems={receipts.length}
            pageSize={receiptPageSize}
            currentPage={receiptPage}
            onPageChange={setReceiptPage}
            onPageSizeChange={setReceiptPageSize}
          />
        </div>
      </main>
    </div>
  );
}

// ============================================================================
// USERS VIEW (admin + platform admin)
// ============================================================================
function UsersView({ api, showNotification }) {
  const { user, isPlatformAdmin } = useAuth();
  const [users, setUsers] = useState([]);
  const [schools, setSchools] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [form, setForm] = useState({
    email: '',
    password: '',
    full_name: '',
    role: 'viewer',
    school_id: user?.school_id ? String(user.school_id) : ''
  });
  const [editUserId, setEditUserId] = useState(null);
  const [editSubmitting, setEditSubmitting] = useState(false);
  const [editForm, setEditForm] = useState({
    email: '',
    full_name: '',
    role: 'viewer',
    is_active: true
  });

  const loadUsers = useCallback(async () => {
    try {
      const params = new URLSearchParams();
      if (isPlatformAdmin && form.school_id) params.set('school_id', form.school_id);
      const query = params.toString();
      const data = await api.request(`/admin/users${query ? `?${query}` : ''}`);
      setUsers(data || []);
    } catch (err) {
      showNotification('Failed to load users: ' + err.message, 'error');
    } finally {
      setLoading(false);
    }
  }, [api, isPlatformAdmin, form.school_id, showNotification]);

  const loadSchools = useCallback(async () => {
    if (!isPlatformAdmin) return;
    try {
      const data = await api.request('/schools');
      setSchools(data || []);
    } catch (err) {
      showNotification('Failed to load schools: ' + err.message, 'error');
    }
  }, [api, isPlatformAdmin, showNotification]);

  useEffect(() => {
    loadSchools();
  }, [loadSchools]);

  useEffect(() => {
    loadUsers();
  }, [loadUsers]);

  const handleCreate = async (e) => {
    e.preventDefault();
    if (!form.email.trim() || !form.password || !form.full_name.trim() || !form.role) {
      showNotification('Email, password, full name and role are required', 'error');
      return;
    }
    if (isPlatformAdmin && !form.school_id) {
      showNotification('Select a school', 'error');
      return;
    }

    setSubmitting(true);
    try {
      const payload = {
        email: form.email.trim(),
        password: form.password,
        full_name: form.full_name.trim(),
        role: form.role
      };
      if (isPlatformAdmin && form.school_id) payload.school_id = parseInt(form.school_id, 10);

      await api.request('/admin/users', {
        method: 'POST',
        body: JSON.stringify(payload)
      });

      showNotification('User created');
      setForm((f) => ({
        ...f,
        email: '',
        password: '',
        full_name: '',
        role: 'viewer'
      }));
      setShowForm(false);
      loadUsers();
    } catch (err) {
      showNotification(err.message || 'Failed to create user', 'error');
    } finally {
      setSubmitting(false);
    }
  };

  const canEditUser = (target) => {
    if (isPlatformAdmin) return true;
    if (!target) return false;
    if (target.school_id !== user?.school_id) return false;
    return target.role !== 'system_admin';
  };

  const openEditUser = (u) => {
    if (!canEditUser(u)) return;
    setEditUserId(u.id);
    setEditForm({
      email: u.email || '',
      full_name: u.full_name || '',
      role: u.role || 'viewer',
      is_active: !!u.is_active
    });
  };

  const cancelEditUser = () => {
    setEditUserId(null);
    setEditForm({ email: '', full_name: '', role: 'viewer', is_active: true });
  };

  const handleUpdateUser = async (e) => {
    e.preventDefault();
    if (!editUserId) return;
    if (!editForm.email.trim() || !editForm.full_name.trim() || !editForm.role) {
      showNotification('Email, full name and role are required', 'error');
      return;
    }
    setEditSubmitting(true);
    try {
      await api.request(`/admin/users/${editUserId}`, {
        method: 'PUT',
        body: JSON.stringify({
          email: editForm.email.trim(),
          full_name: editForm.full_name.trim(),
          role: editForm.role,
          is_active: !!editForm.is_active
        })
      });
      showNotification('User updated');
      cancelEditUser();
      loadUsers();
    } catch (err) {
      showNotification(err.message || 'Failed to update user', 'error');
    } finally {
      setEditSubmitting(false);
    }
  };

  const roleOptions = isPlatformAdmin
    ? ['viewer', 'accountant', 'admin', 'system_admin']
    : ['viewer', 'accountant', 'admin'];

  if (loading) {
    return <LoadingState label="Loading users..." />;
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold text-gray-800 flex items-center gap-2">
          <Users className="w-6 h-6 text-green-600" />
          Users
        </h2>
        <button
          type="button"
          onClick={() => setShowForm(!showForm)}
          className="flex items-center gap-2 bg-green-600 text-white px-4 py-2 rounded-lg hover:bg-green-700"
        >
          <Plus className="w-4 h-4" />
          Add user
        </button>
      </div>

      {showForm && (
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-lg font-medium text-gray-800 mb-4">New user</h3>
          <form onSubmit={handleCreate} className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Full name *</label>
              <input
                type="text"
                value={form.full_name}
                onChange={(e) => setForm((f) => ({ ...f, full_name: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Email *</label>
              <input
                type="email"
                value={form.email}
                onChange={(e) => setForm((f) => ({ ...f, email: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Password *</label>
              <input
                type="password"
                value={form.password}
                onChange={(e) => setForm((f) => ({ ...f, password: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Role *</label>
              <select
                value={form.role}
                onChange={(e) => setForm((f) => ({ ...f, role: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              >
                {roleOptions.map((r) => (
                  <option key={r} value={r}>{r}</option>
                ))}
              </select>
            </div>
            {isPlatformAdmin && (
              <div className="md:col-span-2">
                <label className="block text-sm font-medium text-gray-700 mb-1">School *</label>
                <select
                  value={form.school_id}
                  onChange={(e) => setForm((f) => ({ ...f, school_id: e.target.value }))}
                  className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                >
                  <option value="">Select school</option>
                  {schools.map((s) => (
                    <option key={s.id} value={String(s.id)}>
                      {s.name} ({s.school_id || s.id})
                    </option>
                  ))}
                </select>
              </div>
            )}
            <div className="md:col-span-2 flex gap-2">
              <button
                type="submit"
                disabled={submitting}
                className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700 disabled:bg-gray-400"
              >
                {submitting ? 'Creating...' : 'Create user'}
              </button>
              <button
                type="button"
                onClick={() => setShowForm(false)}
                className="bg-gray-200 px-4 py-2 rounded hover:bg-gray-300"
              >
                Cancel
              </button>
            </div>
          </form>
        </div>
      )}

      {editUserId && (
        <div className="bg-white p-6 rounded-lg shadow border border-blue-100">
          <h3 className="text-lg font-medium text-gray-800 mb-4">Edit user</h3>
          <form onSubmit={handleUpdateUser} className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Full name *</label>
              <input
                type="text"
                value={editForm.full_name}
                onChange={(e) => setEditForm((f) => ({ ...f, full_name: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Email *</label>
              <input
                type="email"
                value={editForm.email}
                onChange={(e) => setEditForm((f) => ({ ...f, email: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Role *</label>
              <select
                value={editForm.role}
                onChange={(e) => setEditForm((f) => ({ ...f, role: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              >
                {roleOptions.map((r) => (
                  <option key={`edit-${r}`} value={r}>{r}</option>
                ))}
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Status</label>
              <select
                value={editForm.is_active ? 'active' : 'inactive'}
                onChange={(e) => setEditForm((f) => ({ ...f, is_active: e.target.value === 'active' }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              >
                <option value="active">Active</option>
                <option value="inactive">Inactive</option>
              </select>
            </div>
            <div className="md:col-span-2 flex gap-2">
              <button
                type="submit"
                disabled={editSubmitting}
                className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 disabled:bg-gray-400"
              >
                {editSubmitting ? 'Saving...' : 'Save changes'}
              </button>
              <button
                type="button"
                onClick={cancelEditUser}
                className="bg-gray-200 px-4 py-2 rounded hover:bg-gray-300"
              >
                Cancel
              </button>
            </div>
          </form>
        </div>
      )}

      <div className="bg-white rounded-lg shadow overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-50">
            <tr>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">User ID</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Name</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Email</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Role</th>
              {isPlatformAdmin && <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">School</th>}
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Status</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Actions</th>
            </tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id} className="border-t hover:bg-gray-50">
                <td className="px-4 py-3 text-sm font-mono">{u.user_id || u.id}</td>
                <td className="px-4 py-3 text-sm font-medium">{u.full_name}</td>
                <td className="px-4 py-3 text-sm text-gray-700">{u.email}</td>
                <td className="px-4 py-3 text-sm capitalize">{u.role}</td>
                {isPlatformAdmin && <td className="px-4 py-3 text-sm text-gray-700">{u.school_id}</td>}
                <td className="px-4 py-3">
                  <span className={`text-xs px-2 py-1 rounded ${u.is_active ? 'bg-green-100 text-green-700' : 'bg-gray-200 text-gray-600'}`}>
                    {u.is_active ? 'Active' : 'Inactive'}
                  </span>
                </td>
                <td className="px-4 py-3 text-sm">
                  {canEditUser(u) ? (
                    <button
                      type="button"
                      onClick={() => openEditUser(u)}
                      className="text-blue-600 hover:underline"
                    >
                      Edit
                    </button>
                  ) : (
                    <span className="text-gray-400">-</span>
                  )}
                </td>
              </tr>
            ))}
            {users.length === 0 && (
              <tr>
                <td colSpan={isPlatformAdmin ? '7' : '6'} className="px-4 py-8 text-center text-gray-500">
                  No users found.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// ============================================================================
// SCHOOLS VIEW (admin only)
// ============================================================================
function SchoolsView({ api, showNotification }) {
  const [schools, setSchools] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [editingSchoolId, setEditingSchoolId] = useState(null);
  const [editSubmitting, setEditSubmitting] = useState(false);
  const [form, setForm] = useState({
    name: '',
    short_name: '',
    address: '',
    phone: '',
    organization_type: 'school',
    logo_url: '',
    primary_color: '#16A34A',
    secondary_color: '#15803D'
  });
  const [editForm, setEditForm] = useState({
    name: '',
    short_name: '',
    address: '',
    phone: '',
    organization_type: 'school',
    logo_url: '',
    primary_color: '#16A34A',
    secondary_color: '#15803D',
    is_active: true
  });

  const loadSchools = useCallback(async () => {
    try {
      const data = await api.request('/schools');
      setSchools(data || []);
    } catch (err) {
      showNotification('Failed to load schools: ' + err.message, 'error');
    } finally {
      setLoading(false);
    }
  }, [api, showNotification]);

  useEffect(() => {
    loadSchools();
  }, [loadSchools]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!form.name.trim()) {
      showNotification('School name is required', 'error');
      return;
    }
    setSubmitting(true);
    try {
      await api.request('/admin/schools', {
        method: 'POST',
        body: JSON.stringify({
          name: form.name.trim(),
          short_name: form.short_name.trim() || undefined,
          address: form.address.trim() || undefined,
          phone: form.phone.trim() || undefined,
          organization_type: form.organization_type || 'school',
          logo_url: form.logo_url.trim() || undefined,
          primary_color: form.primary_color || undefined,
          secondary_color: form.secondary_color || undefined
        })
      });
      showNotification('School created');
      setForm({
        name: '',
        short_name: '',
        address: '',
        phone: '',
        organization_type: 'school',
        logo_url: '',
        primary_color: '#16A34A',
        secondary_color: '#15803D'
      });
      setShowForm(false);
      loadSchools();
    } catch (err) {
      showNotification(err.message || 'Failed to create school', 'error');
    } finally {
      setSubmitting(false);
    }
  };

  const openEditSchool = (s) => {
    setEditingSchoolId(s.id);
    setEditForm({
      name: s.name || '',
      short_name: s.short_name || '',
      address: s.address || '',
      phone: s.phone || '',
      organization_type: s.organization_type || 'school',
      logo_url: s.logo_url || '',
      primary_color: normalizeHexColor(s.primary_color, '#16A34A'),
      secondary_color: normalizeHexColor(s.secondary_color, '#15803D'),
      is_active: !!s.is_active
    });
  };

  const cancelEditSchool = () => {
    setEditingSchoolId(null);
  };

  const handleUpdateSchool = async (e) => {
    e.preventDefault();
    if (!editingSchoolId) return;
    if (!editForm.name.trim()) {
      showNotification('School name is required', 'error');
      return;
    }
    setEditSubmitting(true);
    try {
      await api.request(`/admin/schools/${editingSchoolId}`, {
        method: 'PUT',
        body: JSON.stringify({
          name: editForm.name.trim(),
          short_name: editForm.short_name.trim() || undefined,
          address: editForm.address.trim() || undefined,
          phone: editForm.phone.trim() || undefined,
          organization_type: editForm.organization_type || 'school',
          logo_url: editForm.logo_url.trim() || undefined,
          primary_color: editForm.primary_color || undefined,
          secondary_color: editForm.secondary_color || undefined,
          is_active: !!editForm.is_active
        })
      });
      showNotification('School updated');
      setEditingSchoolId(null);
      loadSchools();
    } catch (err) {
      showNotification(err.message || 'Failed to update school', 'error');
    } finally {
      setEditSubmitting(false);
    }
  };

  if (loading) {
    return <LoadingState label="Loading schools..." />;
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold text-gray-800 flex items-center gap-2">
          <School className="w-6 h-6 text-green-600" />
          Schools
        </h2>
        <button
          type="button"
          onClick={() => setShowForm(!showForm)}
          className="flex items-center gap-2 bg-green-600 text-white px-4 py-2 rounded-lg hover:bg-green-700"
        >
          <Plus className="w-4 h-4" />
          Add school
        </button>
      </div>

      {showForm && (
        <div className="bg-white p-6 rounded-lg shadow">
          <h3 className="text-lg font-medium text-gray-800 mb-4">New school</h3>
          <form onSubmit={handleSubmit} className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Name *</label>
              <input
                type="text"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                placeholder="e.g. Accra Primary School"
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Short name</label>
              <input
                type="text"
                value={form.short_name}
                onChange={(e) => setForm((f) => ({ ...f, short_name: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                placeholder="e.g. APS"
              />
            </div>
            <div className="md:col-span-2">
              <label className="block text-sm font-medium text-gray-700 mb-1">Address</label>
              <input
                type="text"
                value={form.address}
                onChange={(e) => setForm((f) => ({ ...f, address: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                placeholder="Optional"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Phone</label>
              <input
                type="tel"
                value={form.phone}
                onChange={(e) => setForm((f) => ({ ...f, phone: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                placeholder="Optional"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Type</label>
              <select
                value={form.organization_type}
                onChange={(e) => setForm((f) => ({ ...f, organization_type: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              >
                <option value="school">School (Students, Charges)</option>
                <option value="business">Business (Customers, Invoices)</option>
              </select>
            </div>
            <div className="md:col-span-2">
              <label className="block text-sm font-medium text-gray-700 mb-1">Logo URL</label>
              <input
                type="url"
                value={form.logo_url}
                onChange={(e) => setForm((f) => ({ ...f, logo_url: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                placeholder="https://example.com/logo.png"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Primary Color</label>
              <input
                type="color"
                value={normalizeHexColor(form.primary_color, '#16A34A')}
                onChange={(e) => setForm((f) => ({ ...f, primary_color: e.target.value }))}
                className="w-full h-10 px-1 py-1 border rounded focus:ring-2 focus:ring-green-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Secondary Color</label>
              <input
                type="color"
                value={normalizeHexColor(form.secondary_color, '#15803D')}
                onChange={(e) => setForm((f) => ({ ...f, secondary_color: e.target.value }))}
                className="w-full h-10 px-1 py-1 border rounded focus:ring-2 focus:ring-green-500"
              />
            </div>
            <div className="md:col-span-2 flex gap-2">
              <button
                type="submit"
                disabled={submitting}
                className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700 disabled:bg-gray-400"
              >
                {submitting ? 'Creating...' : 'Create school'}
              </button>
              <button
                type="button"
                onClick={() => setShowForm(false)}
                className="bg-gray-200 px-4 py-2 rounded hover:bg-gray-300"
              >
                Cancel
              </button>
            </div>
          </form>
        </div>
      )}

      {editingSchoolId && (
        <div className="bg-white p-6 rounded-lg shadow border border-blue-100">
          <h3 className="text-lg font-medium text-gray-800 mb-4">Edit school</h3>
          <form onSubmit={handleUpdateSchool} className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Name *</label>
              <input
                type="text"
                value={editForm.name}
                onChange={(e) => setEditForm((f) => ({ ...f, name: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Short name</label>
              <input
                type="text"
                value={editForm.short_name}
                onChange={(e) => setEditForm((f) => ({ ...f, short_name: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              />
            </div>
            <div className="md:col-span-2">
              <label className="block text-sm font-medium text-gray-700 mb-1">Address</label>
              <input
                type="text"
                value={editForm.address}
                onChange={(e) => setEditForm((f) => ({ ...f, address: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Phone</label>
              <input
                type="tel"
                value={editForm.phone}
                onChange={(e) => setEditForm((f) => ({ ...f, phone: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Type</label>
              <select
                value={editForm.organization_type}
                onChange={(e) => setEditForm((f) => ({ ...f, organization_type: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              >
                <option value="school">School</option>
                <option value="business">Business</option>
              </select>
            </div>
            <div className="md:col-span-2">
              <label className="block text-sm font-medium text-gray-700 mb-1">Logo URL</label>
              <input
                type="url"
                value={editForm.logo_url}
                onChange={(e) => setEditForm((f) => ({ ...f, logo_url: e.target.value }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Primary Color</label>
              <input
                type="color"
                value={normalizeHexColor(editForm.primary_color, '#16A34A')}
                onChange={(e) => setEditForm((f) => ({ ...f, primary_color: e.target.value }))}
                className="w-full h-10 px-1 py-1 border rounded focus:ring-2 focus:ring-green-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Secondary Color</label>
              <input
                type="color"
                value={normalizeHexColor(editForm.secondary_color, '#15803D')}
                onChange={(e) => setEditForm((f) => ({ ...f, secondary_color: e.target.value }))}
                className="w-full h-10 px-1 py-1 border rounded focus:ring-2 focus:ring-green-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Status</label>
              <select
                value={editForm.is_active ? 'active' : 'inactive'}
                onChange={(e) => setEditForm((f) => ({ ...f, is_active: e.target.value === 'active' }))}
                className="w-full px-3 py-2 border rounded focus:ring-2 focus:ring-green-500"
              >
                <option value="active">Active</option>
                <option value="inactive">Inactive</option>
              </select>
            </div>
            <div className="md:col-span-2 flex gap-2">
              <button
                type="submit"
                disabled={editSubmitting}
                className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 disabled:bg-gray-400"
              >
                {editSubmitting ? 'Saving...' : 'Save changes'}
              </button>
              <button
                type="button"
                onClick={cancelEditSchool}
                className="bg-gray-200 px-4 py-2 rounded hover:bg-gray-300"
              >
                Cancel
              </button>
            </div>
          </form>
        </div>
      )}

      <div className="bg-white rounded-lg shadow overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-50">
            <tr>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Code</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Name</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Type</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Short name</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Theme</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Phone</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Status</th>
              <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">Actions</th>
            </tr>
          </thead>
          <tbody>
            {schools.map((s) => (
              <tr key={s.id} className="border-t hover:bg-gray-50">
                <td className="px-4 py-3 text-sm font-mono">{s.school_id || s.id}</td>
                <td className="px-4 py-3 text-sm font-medium">{s.name}</td>
                <td className="px-4 py-3 text-sm text-gray-600">{s.organization_type === 'business' ? 'Business' : 'School'}</td>
                <td className="px-4 py-3 text-sm text-gray-600">{s.short_name || '-'}</td>
                <td className="px-4 py-3 text-sm text-gray-600">
                  <div className="flex items-center gap-2">
                    <span className="inline-block w-4 h-4 rounded border" style={{ backgroundColor: normalizeHexColor(s.primary_color, '#16A34A') }} />
                    <span className="inline-block w-4 h-4 rounded border" style={{ backgroundColor: normalizeHexColor(s.secondary_color, '#15803D') }} />
                  </div>
                </td>
                <td className="px-4 py-3 text-sm text-gray-600">{s.phone || '-'}</td>
                <td className="px-4 py-3">
                  <span className={`text-xs px-2 py-1 rounded ${s.is_active ? 'bg-green-100 text-green-700' : 'bg-gray-200 text-gray-600'}`}>
                    {s.is_active ? 'Active' : 'Inactive'}
                  </span>
                </td>
                <td className="px-4 py-3 text-sm">
                  <button
                    type="button"
                    onClick={() => openEditSchool(s)}
                    className="text-blue-600 hover:underline"
                  >
                    Edit
                  </button>
                </td>
              </tr>
            ))}
            {schools.length === 0 && (
              <tr>
                <td colSpan="8" className="px-4 py-8 text-center text-gray-500">No schools yet. Add one above.</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// ============================================================================
// MAIN APP
// ============================================================================
function StaffApp({ toasts, onToastClose, showNotification }) {
  const { user, token, isPlatformAdmin, isAdmin, isAccountant } = useAuth();
  const [activeTab, setActiveTab] = useState('dashboard');

  const api = new ApiClient(() => token);
  const labels = getOrgLabels(user?.organization_type || 'school');
  const brandTheme = getBrandTheme(user);

  const navTabs = [
    { key: 'dashboard', label: 'Dashboard' },
    { key: 'students', label: labels.account },
    { key: 'charges', label: labels.obligation },
    { key: 'payments', label: 'Payments' },
    { key: 'reports', label: 'Reports' },
    ...(isAccountant ? [{ key: 'reconciliation', label: 'Reconciliation' }] : []),
    ...(isAccountant ? [{ key: 'bulk', label: 'Bulk' }] : []),
    ...(isAdmin ? [{ key: 'users', label: 'Users' }] : []),
    ...(isPlatformAdmin ? [{ key: 'schools', label: 'Schools' }] : [])
  ];

  return (
    <div className="min-h-screen bg-gray-50">
      <AppHeader brandTheme={brandTheme} />

      <nav className="bg-white shadow-sm border-b">
        <div className="max-w-7xl mx-auto px-4">
          <div className="flex space-x-8">
            {navTabs.map(({ key, label }) => (
              <button
                key={key}
                onClick={() => setActiveTab(key)}
                className="py-4 px-2 border-b-2 font-medium"
                style={activeTab === key
                  ? { borderColor: brandTheme.primary, color: brandTheme.primary }
                  : { borderColor: 'transparent', color: '#6B7280' }
                }
              >
                {label}
              </button>
            ))}
          </div>
        </div>
      </nav>

      <main className="max-w-7xl mx-auto px-4 py-8">
        {activeTab === 'dashboard' && <DashboardView api={api} labels={labels} />}
        {activeTab === 'students' && <StudentsView api={api} showNotification={showNotification} labels={labels} />}
        {activeTab === 'charges' && <ChargesView api={api} showNotification={showNotification} labels={labels} />}
        {activeTab === 'payments' && <PaymentsView api={api} showNotification={showNotification} />}
        {activeTab === 'reconciliation' && isAccountant && <ReconciliationView api={api} showNotification={showNotification} />}
        {activeTab === 'reports' && <ReportsView api={api} showNotification={showNotification} labels={labels} />}
        {activeTab === 'bulk' && isAccountant && <BulkOperationsView api={api} showNotification={showNotification} labels={labels} />}
        {activeTab === 'users' && <UsersView api={api} showNotification={showNotification} />}
        {activeTab === 'schools' && <SchoolsView api={api} showNotification={showNotification} />}
      </main>
    </div>
  );
}

// ============================================================================
// REPORTS VIEW
// ============================================================================
function ReportsView({ api, showNotification, labels }) {
  const { user, isPlatformAdmin } = useAuth();
  const L = labels || getOrgLabels(user?.organization_type || 'school');
  const [reportType, setReportType] = React.useState('payments');
  const [data, setData] = React.useState([]);
  const [loading, setLoading] = React.useState(false);
  const [startDate, setStartDate] = React.useState('');
  const [endDate, setEndDate] = React.useState('');
  const [className, setClassName] = React.useState('');
  const [term, setTerm] = React.useState('');
  const [reportGroup, setReportGroup] = React.useState('class');
  const [page, setPage] = React.useState(1);
  const [pageSize, setPageSize] = React.useState(10);
  const [schools, setSchools] = React.useState([]);
  const [schoolId, setSchoolId] = React.useState(''); // '' = my school; otherwise selected school id

  const endpointMap = {
    payments: 'payments',
    outstanding: 'outstanding-balances',
    collection: 'collection-rate',
    reconciliation: 'reconciliation-summary',
    monthly: 'collection-monthly',
    trends: 'payment-trends'
  };

  const classes = ['All Classes', 'Primary 5', 'Primary 6', 'JHS 1', 'JHS 2', 'JHS 3'];
  const terms = ['2025-T1', '2025-T2', '2025-T3', '2026-T1', '2026-T2', '2026-T3'];

  // initialize default dates (last 30 days)
  React.useEffect(() => {
    const now = new Date();
    const end = now.toISOString().slice(0, 10);
    const startDateObj = new Date(now.getTime() - 30 * 24 * 60 * 60 * 1000);
    const start = startDateObj.toISOString().slice(0, 10);
    setStartDate(start);
    setEndDate(end);
  }, []);

  // Load schools for platform admin (report scoping)
  React.useEffect(() => {
    if (!isPlatformAdmin) return;
    api.request('/schools').then((list) => setSchools(list || [])).catch(() => {});
  }, [isPlatformAdmin, api]);

  const buildQuery = () => {
    const params = new URLSearchParams();
    if (startDate) params.set('start_date', startDate);
    if (endDate) params.set('end_date', endDate);
    if (className && className !== 'All Classes') params.set('class_name', className);
    if (term) params.set('term', term);
    if (reportType === 'monthly') params.set('group_by', reportGroup);
    // Only platform admins can override report school scope.
    if (isPlatformAdmin) {
      const sid = schoolId !== '' ? schoolId : (user?.school_id != null ? String(user.school_id) : '');
      if (sid) params.set('school_id', sid);
    }
    return params.toString() ? `?${params.toString()}` : '';
  };

  const normalizeReportData = (type, res) => {
    if (!res) return [];
    if (type === 'collection' || type === 'reconciliation') {
      if (res.metrics && typeof res.metrics === 'object') return [res.metrics];
      return [];
    }
    if (Array.isArray(res)) return res;
    if (Array.isArray(res.data)) return res.data;
    return [];
  };

  const loadReport = async (type) => {
    setLoading(true);
    try {
      const key = endpointMap[type];
      const q = buildQuery();
      const res = await api.request(`/reports/${key}${q}`, { cache: 'no-store' });
      setData(normalizeReportData(type, res));
    } catch (err) {
      showNotification('Failed to load report: ' + err.message, 'error');
      setData([]);
    } finally {
      setLoading(false);
    }
  };

  React.useEffect(() => {
    if (startDate && endDate) loadReport(reportType);
  }, [reportType, startDate, endDate, className, term, reportGroup, schoolId]);

  React.useEffect(() => {
    setPage(1);
  }, [reportType, startDate, endDate, className, term, reportGroup, schoolId]);
  const formatMonth = (value) => {
    if (!value) return '';
    const d = new Date(value);
    if (!isNaN(d.getTime())) {
      return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`;
    }
    return String(value);
  };

  const renderTrendChart = () => {
    if (reportType !== 'trends' || !Array.isArray(data) || data.length === 0) return null;
    const max = Math.max(...data.map(d => Number(d.total_collected || 0)), 0);
    return (
      <div className="bg-white p-4 rounded-lg shadow">
        <h3 className="text-lg font-semibold mb-3">Payment Trends</h3>
        <div className="flex items-end space-x-2 h-40">
          {data.map((d, i) => {
            const value = Number(d.total_collected || 0);
            const height = max > 0 ? Math.max(4, (value / max) * 140) : 4;
            return (
              <div key={`${d.month}-${i}`} className="flex-1 flex flex-col items-center">
                <div
                  className="w-full bg-green-500 rounded-t"
                  style={{ height: `${height}px` }}
                  title={`GH₵ ${value.toFixed(2)}`}
                />
                <div className="text-xs text-gray-600 mt-1">{formatMonth(d.month)}</div>
              </div>
            );
          })}
        </div>
      </div>
    );
  };

  const totalPages = Math.max(1, Math.ceil(data.length / pageSize));

  React.useEffect(() => {
    if (page > totalPages) setPage(totalPages);
  }, [page, totalPages]);

  const pagedData = data.slice(
    (page - 1) * pageSize,
    page * pageSize
  );

  const exportReport = async () => {
    const token = localStorage.getItem('token');
    const key = endpointMap[reportType];
    const q = buildQuery();
    try {
      const res = await fetch(`${API_URL}/reports/export/${key}${q}`, {
        headers: token ? { Authorization: `Bearer ${token}` } : {}
      });
      if (!res.ok) {
        const txt = await res.text().catch(() => 'Export failed');
        throw new Error(txt || 'Export failed');
      }
      const blob = await res.blob();
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `report-${key}.xlsx`;
      document.body.appendChild(a);
      a.click();
      a.remove();
      window.URL.revokeObjectURL(url);
      showNotification('Report downloaded');
    } catch (err) {
      showNotification(err.message || 'Export failed', 'error');
    }
  };

  const renderTable = () => {
    if (!pagedData || !Array.isArray(pagedData) || data.length === 0) {
      return <div className="text-sm text-gray-500">No rows</div>;
    }
    const headers = Object.keys(pagedData[0] || {});
    return (
      <div className="overflow-x-auto bg-white p-4 rounded-lg shadow">
        <table className="w-full">
          <thead className="bg-gray-50">
            <tr>
              {headers.map(h => (
                <th key={h} className="px-4 py-3 text-left text-sm font-medium text-gray-600">{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {pagedData.map((row, i) => (
              <tr key={i} className="border-t hover:bg-gray-50">
                {headers.map(h => (
                  <td key={h} className="px-4 py-3 text-sm">{String(row[h] ?? '')}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
        <Pagination
          totalItems={data.length}
          pageSize={pageSize}
          currentPage={page}
          onPageChange={setPage}
          onPageSizeChange={setPageSize}
        />
      </div>
    );
  };

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold text-gray-800 mb-4">Reports</h2>
        
        {/* Filter Panel */}
        <div className="bg-white p-6 rounded-lg shadow space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-6 gap-4 items-end">
            {/* Report Type */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Report Type</label>
              <select value={reportType} onChange={(e) => setReportType(e.target.value)} className="w-full border rounded px-3 py-2">
                <option value="payments">Payment Summary</option>
                <option value="outstanding">Outstanding Balances</option>
                <option value="collection">Collection Rate</option>
                <option value="reconciliation">Reconciliation Summary</option>
                <option value="monthly">Monthly Collection (By Group)</option>
                <option value="trends">Payment Trends</option>
              </select>
            </div>

            {/* Date Range */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Start Date</label>
              <input type="date" value={startDate} onChange={(e) => setStartDate(e.target.value)} className="w-full border rounded px-3 py-2" />
            </div>

            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">End Date</label>
              <input type="date" value={endDate} onChange={(e) => setEndDate(e.target.value)} className="w-full border rounded px-3 py-2" />
            </div>

            {/* Class / Department Filter */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">{L.reportClassLabel}</label>
              <select value={className} onChange={(e) => setClassName(e.target.value)} className="w-full border rounded px-3 py-2">
                {classes.map(c => (
                  <option key={c} value={c === 'All Classes' ? '' : c}>{c === 'All Classes' ? L.allClassesOption : c}</option>
                ))}
              </select>
            </div>

            {/* Term / Period Filter */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">{L.reportTermLabel}</label>
              <select value={term} onChange={(e) => setTerm(e.target.value)} className="w-full border rounded px-3 py-2">
                <option value="">{L.allTermsOption}</option>
                {terms.map(t => (
                  <option key={t} value={t}>{t}</option>
                ))}
              </select>
            </div>

            {/* Group By */}
            {reportType === 'monthly' && (
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">Group By</label>
                <select value={reportGroup} onChange={(e) => setReportGroup(e.target.value)} className="w-full border rounded px-3 py-2">
                  <option value="class">{L.reportGroupByClass}</option>
                  <option value="term">{L.reportGroupByTerm}</option>
                  <option value="student">{L.accountSingular}</option>
                </select>
              </div>
            )}

            {/* School (platform admin only: scope report to a school) */}
            {isPlatformAdmin && (
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">School</label>
                <select value={schoolId} onChange={(e) => setSchoolId(e.target.value)} className="w-full border rounded px-3 py-2">
                  <option value="">My school</option>
                  {schools.map((s) => (
                    <option key={s.id} value={String(s.id)}>{s.name}</option>
                  ))}
                </select>
              </div>
            )}
          </div>

          {/* Export Button */}
          <div className="flex justify-end">
            <button onClick={exportReport} className="bg-green-600 text-white px-6 py-2 rounded hover:bg-green-700 flex items-center space-x-2">
              <Download className="w-4 h-4" />
              <span>Export to Excel</span>
            </button>
          </div>
        </div>
      </div>

      {/* Data Table */}
      <div className="space-y-4">
        {renderTrendChart()}
        {loading ? (
          <LoadingState label="Loading report..." />
        ) : (
          renderTable()
        )}
      </div>
    </div>
  );
}

function PortalRoot({ toasts, onToastClose, showNotification }) {
  const { isAuthenticated, loading } = useAuth();
  const { isParentAuthenticated, loading: parentLoading } = useParentAuth();
  const currentPath = window.location.pathname.toLowerCase();
  const hostSurface = detectHostSurface();
  const routeMode = (currentPath.startsWith('/portal') || currentPath.startsWith('/parent'))
    ? 'portal'
    : currentPath.startsWith('/staff')
      ? 'staff'
      : null;
  const initialMode = (() => {
    const path = window.location.pathname.toLowerCase();
    if (path.startsWith('/portal') || path.startsWith('/parent')) return 'portal';
    if (path.startsWith('/staff')) return 'staff';
    const stored = localStorage.getItem('portal_mode') || 'staff';
    return stored === 'parent' ? 'portal' : stored;
  })();
  const [portalMode, setPortalMode] = useState(initialMode);

  const switchToPortal = () => {
    setPortalMode('portal');
    localStorage.setItem('portal_mode', 'portal');
    navigateToSurface('portal');
  };

  const switchToStaff = () => {
    setPortalMode('staff');
    localStorage.setItem('portal_mode', 'staff');
    navigateToSurface('staff');
  };

  if (loading || parentLoading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <LoadingState label="Loading session..." />
      </div>
    );
  }

  let effectiveMode = routeMode || (isParentAuthenticated && !isAuthenticated ? 'portal' : portalMode);
  if (hostSurface === 'portal') effectiveMode = 'portal';
  if (hostSurface === 'staff') effectiveMode = 'staff';

  if (effectiveMode === 'portal') {
    if (isParentAuthenticated) {
      return (
        <>
          <ToastContainer toasts={toasts} onClose={onToastClose} />
          <ParentPortal showNotification={showNotification} />
        </>
      );
    }
    return (
      <>
        <ToastContainer toasts={toasts} onClose={onToastClose} />
        <PortalLoginPage onSwitchToStaff={switchToStaff} showNotification={showNotification} hostSurface={hostSurface} />
      </>
    );
  }

  if (isAuthenticated) {
    return (
      <>
        <ToastContainer toasts={toasts} onClose={onToastClose} />
        <StaffApp toasts={toasts} onToastClose={onToastClose} showNotification={showNotification} />
      </>
    );
  }

  return (
    <>
      <ToastContainer toasts={toasts} onClose={onToastClose} />
      <StaffLoginPage onSwitchToPortal={switchToPortal} hostSurface={hostSurface} />
    </>
  );
}

export default function KoboTC() {
  const [toasts, setToasts] = useState([]);

  const removeToast = (id) => {
    setToasts(prev => prev.filter(t => t.id !== id));
  };

  const showNotification = (message, type = 'success', durationMs = 5000) => {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2, 9)}`;
    setToasts(prev => [...prev, { id, message, type }]);
    setTimeout(() => removeToast(id), durationMs);
  };

  return (
    <AuthProvider>
      <ParentAuthProvider>
        <PortalRoot
          toasts={toasts}
          onToastClose={removeToast}
          showNotification={showNotification}
        />
      </ParentAuthProvider>
    </AuthProvider>
  );
}


