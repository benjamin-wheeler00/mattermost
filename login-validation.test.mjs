import assert from 'node:assert/strict';
import {test} from 'node:test';
import {submitLogin} from './login-validation.mjs';

const unexpectedSignIn = () => assert.fail('Sign-in should not be called');

test('rejects a whitespace-only username', async () => {
    assert.deepEqual(await submitLogin('  ', 'password', unexpectedSignIn), {
        submitted: false,
        errors: {username: 'Enter your username.'},
    });
});

test('rejects an empty password', async () => {
    assert.deepEqual(await submitLogin('student', '', unexpectedSignIn), {
        submitted: false,
        errors: {password: 'Enter your password.'},
    });
});

test('reports both missing fields', async () => {
    assert.deepEqual(await submitLogin('', '', unexpectedSignIn), {
        submitted: false,
        errors: {username: 'Enter your username.', password: 'Enter your password.'},
    });
});

test('submits complete credentials and preserves password spaces', async () => {
    const signIn = async (username, password) => {
        assert.equal(username, 'student');
        assert.equal(password, ' example ');
        return {ok: true};
    };

    assert.deepEqual(await submitLogin(' student ', ' example ', signIn), {
        submitted: true,
        response: {ok: true},
    });
});

test('passes a rejected credential response to the caller', async () => {
    const signIn = async () => ({ok: false, status: 401});

    assert.deepEqual(await submitLogin('student', 'wrong-password', signIn), {
        submitted: true,
        response: {ok: false, status: 401},
    });
});
