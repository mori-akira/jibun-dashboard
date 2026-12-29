# UserApi

All URIs are relative to *http://localhost:4011*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getUsers**](UserApi.md#getUsers) | **GET** /users | ユーザ情報取得 |
| [**putPassword**](UserApi.md#putPassword) | **PUT** /users/password | パスワード更新 |
| [**putUsers**](UserApi.md#putUsers) | **PUT** /users | ユーザ情報更新 |


<a name="getUsers"></a>
# **getUsers**
> user getUsers()

ユーザ情報取得

    アクセストークンを用いて、現在ログイン中のユーザ情報を取得する

### Parameters
This endpoint does not need any parameter.

### Return type

[**user**](../Models/user.md)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

<a name="putPassword"></a>
# **putPassword**
> putPassword(password)

パスワード更新

    パスワード情報を更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **password** | [**password**](../Models/password.md)|  | [optional] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

<a name="putUsers"></a>
# **putUsers**
> putUsers(userBase)

ユーザ情報更新

    アクセストークンを用いて、現在ログイン中のユーザ情報を更新する

### Parameters

|Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **userBase** | [**userBase**](../Models/userBase.md)|  | [optional] |

### Return type

null (empty response body)

### Authorization

[CognitoJwtAuth](../README.md#CognitoJwtAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

