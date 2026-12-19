# MailServerStatusVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SmtpEnable** | Pointer to **bool** | Enable SMTP mail server | [optional] 

## Methods

### NewMailServerStatusVO

`func NewMailServerStatusVO() *MailServerStatusVO`

NewMailServerStatusVO instantiates a new MailServerStatusVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMailServerStatusVOWithDefaults

`func NewMailServerStatusVOWithDefaults() *MailServerStatusVO`

NewMailServerStatusVOWithDefaults instantiates a new MailServerStatusVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSmtpEnable

`func (o *MailServerStatusVO) GetSmtpEnable() bool`

GetSmtpEnable returns the SmtpEnable field if non-nil, zero value otherwise.

### GetSmtpEnableOk

`func (o *MailServerStatusVO) GetSmtpEnableOk() (*bool, bool)`

GetSmtpEnableOk returns a tuple with the SmtpEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmtpEnable

`func (o *MailServerStatusVO) SetSmtpEnable(v bool)`

SetSmtpEnable sets SmtpEnable field to given value.

### HasSmtpEnable

`func (o *MailServerStatusVO) HasSmtpEnable() bool`

HasSmtpEnable returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


