# EmailSetting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthEnable** | Pointer to **bool** | Whether to enable the authentication setting. | [optional] 
**AuthTimeout** | [**AuthTimeoutSetting**](AuthTimeoutSetting.md) | Portal auth timeout setting. | 
**CodeLength** | **int32** | Verification code length. | 
**Content** | **string** | Email content. | 
**FreeAuthTimeout** | **int32** | Email free auth timeout setting. | 
**Password** | Pointer to **string** | Password used for authentication. Should not be null if the authentication setting is enabled. | [optional] 
**Port** | Pointer to **int32** | SMTP server port, should be within the range of 1–65535. | [optional] 
**SenderAddress** | Pointer to **string** | Sender&#39;s email address. | [optional] 
**SmtpMode** | **int32** | SMTP configuration mode. 0: Use the Controller global SMTP configuration. 1: Use a custom SMTP configuration. SMTP server related parameters are required. | 
**SmtpServer** | Pointer to **string** | SMTP server address. | [optional] 
**SslEnable** | Pointer to **bool** | Whether to enable the ssl setting. | [optional] 
**Title** | **string** | Email title. | 
**Username** | Pointer to **string** | Username used for authentication. Should not be null if the authentication setting is enabled. | [optional] 

## Methods

### NewEmailSetting

`func NewEmailSetting(authTimeout AuthTimeoutSetting, codeLength int32, content string, freeAuthTimeout int32, smtpMode int32, title string, ) *EmailSetting`

NewEmailSetting instantiates a new EmailSetting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailSettingWithDefaults

`func NewEmailSettingWithDefaults() *EmailSetting`

NewEmailSettingWithDefaults instantiates a new EmailSetting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthEnable

`func (o *EmailSetting) GetAuthEnable() bool`

GetAuthEnable returns the AuthEnable field if non-nil, zero value otherwise.

### GetAuthEnableOk

`func (o *EmailSetting) GetAuthEnableOk() (*bool, bool)`

GetAuthEnableOk returns a tuple with the AuthEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthEnable

`func (o *EmailSetting) SetAuthEnable(v bool)`

SetAuthEnable sets AuthEnable field to given value.

### HasAuthEnable

`func (o *EmailSetting) HasAuthEnable() bool`

HasAuthEnable returns a boolean if a field has been set.

### GetAuthTimeout

`func (o *EmailSetting) GetAuthTimeout() AuthTimeoutSetting`

GetAuthTimeout returns the AuthTimeout field if non-nil, zero value otherwise.

### GetAuthTimeoutOk

`func (o *EmailSetting) GetAuthTimeoutOk() (*AuthTimeoutSetting, bool)`

GetAuthTimeoutOk returns a tuple with the AuthTimeout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthTimeout

`func (o *EmailSetting) SetAuthTimeout(v AuthTimeoutSetting)`

SetAuthTimeout sets AuthTimeout field to given value.


### GetCodeLength

`func (o *EmailSetting) GetCodeLength() int32`

GetCodeLength returns the CodeLength field if non-nil, zero value otherwise.

### GetCodeLengthOk

`func (o *EmailSetting) GetCodeLengthOk() (*int32, bool)`

GetCodeLengthOk returns a tuple with the CodeLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodeLength

`func (o *EmailSetting) SetCodeLength(v int32)`

SetCodeLength sets CodeLength field to given value.


### GetContent

`func (o *EmailSetting) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *EmailSetting) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *EmailSetting) SetContent(v string)`

SetContent sets Content field to given value.


### GetFreeAuthTimeout

`func (o *EmailSetting) GetFreeAuthTimeout() int32`

GetFreeAuthTimeout returns the FreeAuthTimeout field if non-nil, zero value otherwise.

### GetFreeAuthTimeoutOk

`func (o *EmailSetting) GetFreeAuthTimeoutOk() (*int32, bool)`

GetFreeAuthTimeoutOk returns a tuple with the FreeAuthTimeout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFreeAuthTimeout

`func (o *EmailSetting) SetFreeAuthTimeout(v int32)`

SetFreeAuthTimeout sets FreeAuthTimeout field to given value.


### GetPassword

`func (o *EmailSetting) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *EmailSetting) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *EmailSetting) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *EmailSetting) HasPassword() bool`

HasPassword returns a boolean if a field has been set.

### GetPort

`func (o *EmailSetting) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *EmailSetting) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *EmailSetting) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *EmailSetting) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetSenderAddress

`func (o *EmailSetting) GetSenderAddress() string`

GetSenderAddress returns the SenderAddress field if non-nil, zero value otherwise.

### GetSenderAddressOk

`func (o *EmailSetting) GetSenderAddressOk() (*string, bool)`

GetSenderAddressOk returns a tuple with the SenderAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderAddress

`func (o *EmailSetting) SetSenderAddress(v string)`

SetSenderAddress sets SenderAddress field to given value.

### HasSenderAddress

`func (o *EmailSetting) HasSenderAddress() bool`

HasSenderAddress returns a boolean if a field has been set.

### GetSmtpMode

`func (o *EmailSetting) GetSmtpMode() int32`

GetSmtpMode returns the SmtpMode field if non-nil, zero value otherwise.

### GetSmtpModeOk

`func (o *EmailSetting) GetSmtpModeOk() (*int32, bool)`

GetSmtpModeOk returns a tuple with the SmtpMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmtpMode

`func (o *EmailSetting) SetSmtpMode(v int32)`

SetSmtpMode sets SmtpMode field to given value.


### GetSmtpServer

`func (o *EmailSetting) GetSmtpServer() string`

GetSmtpServer returns the SmtpServer field if non-nil, zero value otherwise.

### GetSmtpServerOk

`func (o *EmailSetting) GetSmtpServerOk() (*string, bool)`

GetSmtpServerOk returns a tuple with the SmtpServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmtpServer

`func (o *EmailSetting) SetSmtpServer(v string)`

SetSmtpServer sets SmtpServer field to given value.

### HasSmtpServer

`func (o *EmailSetting) HasSmtpServer() bool`

HasSmtpServer returns a boolean if a field has been set.

### GetSslEnable

`func (o *EmailSetting) GetSslEnable() bool`

GetSslEnable returns the SslEnable field if non-nil, zero value otherwise.

### GetSslEnableOk

`func (o *EmailSetting) GetSslEnableOk() (*bool, bool)`

GetSslEnableOk returns a tuple with the SslEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslEnable

`func (o *EmailSetting) SetSslEnable(v bool)`

SetSslEnable sets SslEnable field to given value.

### HasSslEnable

`func (o *EmailSetting) HasSslEnable() bool`

HasSslEnable returns a boolean if a field has been set.

### GetTitle

`func (o *EmailSetting) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *EmailSetting) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *EmailSetting) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetUsername

`func (o *EmailSetting) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *EmailSetting) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *EmailSetting) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *EmailSetting) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


