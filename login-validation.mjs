export async function submitLogin(username, password, signIn) {
    const loginId = username.trim();
    const errors = {};

    if (loginId === '') {
        errors.username = 'Enter your username.';
    }

    if (password.length === 0) {
        errors.password = 'Enter your password.';
    }

    if (Object.keys(errors).length > 0) {
        return {submitted: false, errors};
    }

    const response = await signIn(loginId, password);
    return {submitted: true, response};
}
